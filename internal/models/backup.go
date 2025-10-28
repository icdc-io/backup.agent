package models

type Backup struct {
	UUID         string       `json:"uuid"`
	CheckpointID string       `json:"checkpoint_id"`
	VMID         string       `json:"vm_id"`
	JobID        uint         `json:"job_id"`
	Disks        []BackupDisk `json:"disks"`
}

func NewBackup(vmID string, jobID uint, checkpointID string) *Backup {
	return &Backup{
		VMID:         vmID,
		JobID:        jobID,
		CheckpointID: checkpointID,
	}
}

func (b *Backup) GetDiskIDs() []string {
	diskIDs := make([]string, 0, len(b.Disks))
	for _, disk := range b.Disks {
		diskIDs = append(diskIDs, disk.DiskUUID)
	}
	return diskIDs
}
