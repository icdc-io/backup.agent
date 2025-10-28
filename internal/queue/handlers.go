package queue

import (
	"backup-agent/internal/models"
	"backup-agent/internal/services"
	"encoding/json"

	"github.com/sirupsen/logrus"
)

type MessageHandlers struct {
	jobService *services.JobService
}

func NewMessageHandlers(jobService *services.JobService) *MessageHandlers {
	return &MessageHandlers{
		jobService: jobService,
	}
}

func (h *MessageHandlers) ProviderHandler(message []byte) error {
	logrus.WithField("body", string(message)).Info("processing provider message")

	var jobMessage models.JobMessage
	if err := json.Unmarshal(message, &jobMessage); err != nil {
		return err
	}

	jobID, err := h.jobService.RegisterJob(&jobMessage)
	if err != nil {
		return err
	}

	logrus.WithField("job-id", jobID).Info("job registered")
	return nil
}

func (h *MessageHandlers) JobHandler(message []byte) error {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})

	var jobMessage models.JobMessage
	if err := json.Unmarshal(message, &jobMessage); err != nil {
		return err
	}

	log.WithField("job-message", jobMessage).Info("processing job message")
	go func() {
		err := h.jobService.ProcessJob(&jobMessage)
		if err != nil {
			logrus.WithError(err).Error("failed to process job")
		}
	}()

	return nil
}
