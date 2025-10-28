package models

type BackupDisk struct {
	BackupUUID            string `json:"backup_uuid"`
	Phase                 string `json:"phase"`
	DiskUUID              string `json:"disk_uuid"`
	ImageTransferID       string `json:"image_transfer_id"`
	ImageTransferURL      string `json:"image_transfer_url"`
	ImageTransferProxyURL string `json:"image_transfer_proxy_url"`
	Interface             string `json:"interface"`
	Bootable              bool   `json:"bootable"`
}

func (d *BackupDisk) SetTransferInfo(transferId, transferUrl, proxyUrl string) {
	d.ImageTransferID = transferId
	d.ImageTransferURL = transferUrl
	d.ImageTransferProxyURL = proxyUrl
}
