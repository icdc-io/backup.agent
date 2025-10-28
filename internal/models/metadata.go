package models

import "time"

type Metadata struct {
	Job          `json:"job"`
	SourceVM     VM `json:"source_vm"`
	RestorePoint `json:"restore_point"`
}

type VM struct {
	Hypervisor  string `json:"hypervisor"`
	Id          string `json:"id"`
	Name        string `json:"name"`
	IPAddresses string `json:"ip_addresses"`
	Cluster     string `json:"cluster"`
	Datacenter  string `json:"datacenter"`
}

type RestorePoint struct {
	CheckpointID string    `json:"checkpoint_id"`
	Timestamp    time.Time `json:"timestamp"`
	Type         string    `json:"type"`
	Disks        []Disk    `json:"disks"`
}

type Disk struct {
	Bootable  bool   `json:"bootable"`
	Interface string `json:"interface"`
	Files     []Part `json:"files"`
}

type Part struct {
	Type  string `json:"type"`
	Path  string `json:"path"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Size  int64  `json:"size"`
	Zero  bool   `json:"zero"`
}

func NewMetadataFromJob(job *Job) *Metadata {
	return &Metadata{
		Job: Job{
			JobID:     job.JobID,
			CreatedAt: job.CreatedAt,
			AgentID:   job.AgentID,
		},
		SourceVM: VM{
			Hypervisor: "ovirt",
			Id:         job.InstanceID,
			Name:       job.InstanceName,
		},
		RestorePoint: RestorePoint{
			CheckpointID: job.Backup.CheckpointID,
			Type:         "full",
			Timestamp:    job.CreatedAt,
		},
	}
}
