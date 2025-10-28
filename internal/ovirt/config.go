package ovirt

import (
	"backup-agent/internal/config"
	"backup-agent/internal/interfaces"
	"fmt"

	ovirtsdk4 "github.com/ovirt/go-ovirt"
	"github.com/sirupsen/logrus"
)

type OvirtClient struct {
	conn *ovirtsdk4.Connection
	cfg  *config.OvirtConfig
}

func NewOvirtClient(cfg *config.OvirtConfig) interfaces.OvirtClient {
	return &OvirtClient{cfg: cfg}
}

func (o *OvirtClient) Initialize() error {
	logrus.Info("initializing oVirt connection")

	conn, err := ovirtsdk4.NewConnectionBuilder().
		URL(o.cfg.Endpoint).
		Username(o.cfg.Username).
		Password(o.cfg.Password).
		Insecure(true).
		Compress(true).
		Timeout(o.cfg.Timeout).
		Build()

	if err != nil {
		return fmt.Errorf("failed to connect to oVirt: %w", err)
	}

	o.conn = conn
	logrus.Info("successfully connected to oVirt")
	return nil
}

func (o *OvirtClient) Close() error {
	if o.conn != nil {
		return o.conn.Close()
	}
	return nil
}
