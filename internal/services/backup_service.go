package services

import (
	"backup-agent/internal/interfaces"
	"backup-agent/internal/models"
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/cheggaaa/pb/v3"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type BackupService struct {
	ovirt interfaces.OvirtClient
}

func NewBackupService(ovirt interfaces.OvirtClient) *BackupService {
	return &BackupService{
		ovirt: ovirt,
	}
}

func (s *BackupService) CreateBackup(job *models.Job) error {
	backup := models.NewBackup(job.InstanceID, job.ID, "")
	backup.UUID = uuid.New().String()

	diskIDs, err := s.ovirt.GetBackupParts(job.InstanceID)
	if err != nil {
		return fmt.Errorf("failed to get backup parts: %w", err)
	}

	logrus.WithField("disk-ids", diskIDs).Info("creating backup disks")

	for _, diskID := range diskIDs {
		disk := &models.BackupDisk{
			BackupUUID: backup.UUID,
			DiskUUID:   diskID,
			Phase:      "created",
		}
		backup.Disks = append(backup.Disks, *disk)
	}

	job.Backup = *backup

	return nil
}

func (s *BackupService) ProcessBackup(job *models.Job) error {
	diskIDs := job.Backup.GetDiskIDs()
	backupUUID, err := s.ovirt.RunBackup(job.Backup.VMID, diskIDs)
	if err != nil {
		return fmt.Errorf("failed to run backup: %w", err)
	}

	job.Backup.UUID = backupUUID

	logrus.WithField("uuid", backupUUID).Info("backup initialized")
	return nil
}

func (s *BackupService) TransferBackup(job *models.Job) error {
	for i := range job.Backup.Disks {
		disk := &job.Backup.Disks[i]
		transferId, transferUrl, proxyUrl, err := s.ovirt.CreateBackupImageTransfer(job.Backup.UUID, disk.DiskUUID)

		if err != nil {
			return fmt.Errorf("failed to create backup image transfer: %w", err)
		}

		disk.SetTransferInfo(transferId, transferUrl, proxyUrl)
	}

	for _, disk := range job.Backup.Disks {
		if err := s.Stream(disk, job.Storage); err != nil {
			return fmt.Errorf("failed to stream backup image: %w", err)
		}

		if err := s.ovirt.FinalizeImageTransfer(disk.ImageTransferID); err != nil {
			logrus.WithError(err).Warn("failed to finalize image transfer")
			continue
		}
	}
	return nil
}

func (s *BackupService) FinalizeBackup(job *models.Job) error {
	metadata := models.NewMetadataFromJob(job)

	logrus.WithField("metadata", metadata).Info("prepared metadata")

	err := s.ovirt.FinalizeBackup(job.Backup.VMID, job.Backup.UUID)
	if err != nil {
		return fmt.Errorf("failed to finalize backup: %w", err)
	}
	return nil
}

func (s *BackupService) Stream(disk models.BackupDisk, storage models.Storage) error {
	logrus.WithFields(logrus.Fields{
		"storage_type": storage.StorageType,
		"disk_id":      disk.DiskUUID,
	}).Info("stream method called")

	logrus.Info("check available url")
	url, err := TransferUrl(disk.ImageTransferURL, disk.ImageTransferProxyURL)

	if err != nil {
		return err
	}

	switch storage.StorageType {
	case "s3":
		if err := StreamToS3(url, disk.DiskUUID, storage); err != nil {
			return fmt.Errorf("failed to stream to S3: %w", err)
		}
	case "local":
		if err := StreamToLocal(url, storage.LocalPath); err != nil {
			return fmt.Errorf("failed to stream to local: %w", err)
		}
	}

	return nil
}

func StreamToLocal(url, path string) error {
	logrus.WithFields(logrus.Fields{
		"transfer-url": url,
		"path":         path,
	}).Info("downloading backup disk")

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to make GET request: %w", err)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logrus.WithError(err).Error("failed to close body")
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-200 status: %s", resp.Status)
	}

	fileSize, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil || fileSize <= 0 {
		return fmt.Errorf("invalid or missing Content-Length header")
	}

	outFile, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer func(outFile *os.File) {
		err := outFile.Close()
		if err != nil {
			logrus.WithError(err).Error("failed to close output file")
		}
	}(outFile)

	bar := pb.Full.Start64(fileSize)
	defer bar.Finish()

	reader := bar.NewProxyReader(resp.Body)

	_, err = io.Copy(outFile, reader)
	if err != nil {
		return fmt.Errorf("failed to write to output file: %w", err)
	}

	return nil

}

func StreamToS3(url, diskId string, storage models.Storage) error {
	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String(storage.S3Region),
		Endpoint:         aws.String(storage.S3Endpoint),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(storage.S3AccessKey, storage.S3SecretKey, ""),
	})

	if err != nil {
		return err
	}

	s3client := s3.New(sess)

	logrus.WithFields(logrus.Fields{
		"transfer-url": url,
		"bucket":       storage.S3Bucket,
		"disk-id":      diskId,
	}).Info("upload disk to s3")

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to make GET request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logrus.WithError(err).Error("failed to close body")
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-200 status: %s", resp.Status)
	}

	fileSize, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil || fileSize <= 0 {
		return fmt.Errorf("invalid or missing Content-Length header")
	}

	multiPartUpload, err := s3client.CreateMultipartUpload(&s3.CreateMultipartUploadInput{
		Bucket: aws.String(storage.S3Bucket),
		Key:    aws.String(diskId),
		ACL:    aws.String("public-read"),
	})
	if err != nil {
		return fmt.Errorf("failed to initiate multipart upload: %w", err)
	}

	uploadID := multiPartUpload.UploadId
	partSize := int64(15 << 20)
	bufferSize := int64(1 << 20)
	var parts []*s3.CompletedPart
	var partNumber int64 = 1

	for {
		partBuf := make([]byte, partSize)
		partOffset := int64(0)

		for partOffset < partSize {
			buf := make([]byte, bufferSize)
			n, err := resp.Body.Read(buf)
			if n > 0 {
				copy(partBuf[partOffset:], buf[:n])
				partOffset += int64(n)
			}

			if err == io.EOF {
				break
			} else if err != nil {
				return fmt.Errorf("error reading from source: %w", err)
			}
		}

		if partOffset > 0 {
			part, err := s3client.UploadPart(&s3.UploadPartInput{
				Bucket:     aws.String(storage.S3Bucket),
				Key:        aws.String(diskId),
				PartNumber: aws.Int64(partNumber),
				UploadId:   uploadID,
				Body:       bytes.NewReader(partBuf[:partOffset]),
			})
			if err != nil {
				return fmt.Errorf("failed to upload part %d: %w", partNumber, err)
			}

			parts = append(parts, &s3.CompletedPart{
				ETag:       part.ETag,
				PartNumber: aws.Int64(partNumber),
			})

			partNumber++
		}

		if partOffset < partSize {
			break
		}
	}

	_, err = s3client.CompleteMultipartUpload(&s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(storage.S3Bucket),
		Key:      aws.String(diskId),
		UploadId: uploadID,
		MultipartUpload: &s3.CompletedMultipartUpload{
			Parts: parts,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to complete multipart upload: %w", err)
	}

	return nil
}

func TransferUrl(url, proxyUrl string) (string, error) {
	if isUrlAvailable(url) {
		return url, nil
	} else if isUrlAvailable(proxyUrl) {
		return proxyUrl, nil
	} else {
		return "", fmt.Errorf("transfer url is not available")
	}
}

func isUrlAvailable(url string) bool {
	logrus.WithField("transfer-url", url).Info("checking url availability")
	logrus.WithField("url", url).Info("checking url availability")

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	resp, err := client.Get(url)
	if err != nil {
		logrus.WithError(err).Error("failed to check URL availability")
		return false
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logrus.WithError(err).Error("failed to close body")
		}
	}(resp.Body)

	return resp.StatusCode == 200
}
