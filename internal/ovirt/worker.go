package ovirt

import (
	"fmt"
	"time"

	ovirtsdk "github.com/ovirt/go-ovirt"
	"github.com/sirupsen/logrus"
)

func (o *OvirtClient) RunBackup(vmID string, diskIDs []string) (string, error) {
	if o.conn == nil {
		return "", fmt.Errorf("oVirt connection not initialized")
	}

	var disks []*ovirtsdk.Disk
	for _, diskID := range diskIDs {
		disks = append(disks, ovirtsdk.NewDiskBuilder().Id(diskID).MustBuild())
	}

	backupBuilder := ovirtsdk.NewBackupBuilder().
		Vm(ovirtsdk.NewVmBuilder().Id(vmID).MustBuild()).
		DisksOfAny(disks...)

	resp, err := o.conn.SystemService().VmsService().VmService(vmID).BackupsService().Add().
		Backup(backupBuilder.MustBuild()).Send()

	if err != nil {
		return "", fmt.Errorf("failed to start backup: %w", err)
	}

	backupID := resp.MustBackup().MustId()
	if err := o.WaitBackupPhase(vmID, backupID, "ready"); err != nil {
		return "", fmt.Errorf("failed to wait for backup phase: %w", err)
	}

	return backupID, nil
}

func (o *OvirtClient) FinalizeBackup(vmID, backupID string) error {
	if o.conn == nil {
		return fmt.Errorf("oVirt connection not initialized")
	}

	_, err := o.conn.SystemService().
		VmsService().
		VmService(vmID).
		BackupsService().
		BackupService(backupID).
		Finalize().
		Send()

	if err != nil {
		return fmt.Errorf("failed to send finalize action: %w", err)
	}

	if err := o.WaitBackupPhase(vmID, backupID, "succeeded"); err != nil {
		return fmt.Errorf("failed to wait for backup phase: %w", err)
	}

	return nil
}

func (o *OvirtClient) CreateBackupImageTransfer(backupID, diskID string) (string, string, string, error) {
	if o.conn == nil {
		return "", "", "", fmt.Errorf("oVirt connection not initialized")
	}

	logrus.WithFields(logrus.Fields{
		"backupID": backupID,
		"diskID":   diskID,
	}).Debug("creating image transfer")

	imageTransfer, err := o.conn.SystemService().
		ImageTransfersService().
		Add().
		ImageTransfer(
			ovirtsdk.NewImageTransferBuilder().
				Image(ovirtsdk.NewImageBuilder().Id(diskID).MustBuild()).
				Backup(ovirtsdk.NewBackupBuilder().Id(backupID).MustBuild()).
				Direction(ovirtsdk.IMAGETRANSFERDIRECTION_DOWNLOAD).
				Format(ovirtsdk.DISKFORMAT_RAW).
				MustBuild(),
		).
		Send()

	if err != nil {
		return "", "", "", fmt.Errorf("failed to create image transfer: %w", err)
	}

	return imageTransfer.MustImageTransfer().MustId(), imageTransfer.MustImageTransfer().MustTransferUrl(), imageTransfer.MustImageTransfer().MustProxyUrl(), nil
}

func (o *OvirtClient) GetBackupParts(vmID string) ([]string, error) {
	if o.conn == nil {
		return nil, fmt.Errorf("oVirt connection not initialized")
	}

	logrus.WithField("vm-id", vmID).Info("getting disks...")
	diskAttachments, err := o.conn.SystemService().VmsService().VmService(vmID).DiskAttachmentsService().List().Send()

	if err != nil {
		return nil, fmt.Errorf("failed to get disk attachments: %w", err)
	}

	var diskIDs []string
	for _, diskAttachment := range diskAttachments.MustAttachments().Slice() {
		disk := diskAttachment.MustDisk()
		diskIDs = append(diskIDs, disk.MustId())
	}

	return diskIDs, nil
}

func (o *OvirtClient) WaitBackupPhase(vmID, backupID, targetPhase string) error {
	if o.conn == nil {
		return fmt.Errorf("oVirt connection not initialized")
	}

	for {
		r, err := o.conn.SystemService().VmsService().VmService(vmID).BackupsService().BackupService(backupID).Get().Send()
		if err != nil {
			return fmt.Errorf("failed to get backup status: %w", err)
		}

		currentPhase := string(r.MustBackup().MustPhase())
		if currentPhase == targetPhase {
			return nil
		}

		logrus.WithFields(logrus.Fields{
			"current-phase": currentPhase,
			"target-phase":  targetPhase,
		}).Info("waiting for backup phase")

		time.Sleep(10 * time.Second)
	}
}

func (o *OvirtClient) WaitImageTransferPhase(transferID, targetPhase string) error {
	if o.conn == nil {
		return fmt.Errorf("oVirt connection not initialized")
	}

	for {
		r, err := o.conn.SystemService().ImageTransfersService().ImageTransferService(transferID).Get().Send()
		if err != nil {
			return fmt.Errorf("failed to get backup status: %w", err)
		}

		currentPhase := string(r.MustImageTransfer().MustPhase())
		if currentPhase == targetPhase {
			return nil
		}

		logrus.WithFields(logrus.Fields{
			"current-phase": currentPhase,
			"target-phase":  targetPhase,
		}).Info("waiting for transfer phase")

		time.Sleep(3 * time.Second)
	}
}

func (o *OvirtClient) FinalizeImageTransfer(transferID string) error {
	if o.conn == nil {
		return fmt.Errorf("oVirt connection not initialized")
	}

	_, err := o.conn.SystemService().
		ImageTransfersService().
		ImageTransferService(transferID).
		Finalize().
		Send()

	if err != nil {
		return fmt.Errorf("failed to send finalize action: %w", err)
	}

	if err := o.WaitImageTransferPhase(transferID, "finished_success"); err != nil {
		return fmt.Errorf("failed to wait for backup phase: %w", err)
	}

	return nil
}
