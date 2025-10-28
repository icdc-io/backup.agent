package main

import (
	"backup-agent/internal/config"
	"backup-agent/internal/ovirt"
	"backup-agent/internal/queue"
	"backup-agent/internal/services"
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Warn("failed to load .env file")
	}

	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("failed to load configuration")
	}

	ovirtClient := ovirt.NewOvirtClient(&cfg.Ovirt)
	if err := ovirtClient.Initialize(); err != nil {
		logrus.WithError(err).Fatal("failed to initialize oVirt client")
	}
	defer func() {
		if closeErr := ovirtClient.Close(); closeErr != nil {
			logrus.WithError(closeErr).Error("failed to close oVirt client")
		}
	}()

	messageQueue := queue.NewRabbitMQ(&cfg.RabbitMQ)
	if err := messageQueue.Initialize(); err != nil {
		logrus.WithError(err).Fatal("failed to initialize message queue")
	}
	defer func() {
		if closeErr := messageQueue.Close(); closeErr != nil {
			logrus.WithError(closeErr).Error("failed to close message queue")
		}
	}()

	agentID := os.Getenv("BACKUP_AGENT_ID")

	if agentID == "" {
		agentID = uuid.New().String()
	}

	backupService := services.NewBackupService(ovirtClient)
	jobService := services.NewJobService(messageQueue, backupService, agentID)
	handlers := queue.NewMessageHandlers(jobService)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	providerQueueName := os.Getenv("AMQP_PROVIDER_QUEUE")
	if providerQueueName == "" {
		providerQueueName = "provider-queue"
	}

	jobsQueueName := os.Getenv("AMQP_JOBS_QUEUE")
	if jobsQueueName == "" {
		jobsQueueName = "jobs-queue"
	}

	if err := messageQueue.Consume(ctx, providerQueueName, handlers.ProviderHandler); err != nil {
		logrus.WithError(err).Fatal("failed to start consuming provider messages")
	}

	if err := messageQueue.Consume(ctx, jobsQueueName, handlers.JobHandler); err != nil {
		logrus.WithError(err).Fatal("failed to start consuming job messages")
	}

	logrus.WithFields(logrus.Fields{
		"agent_id": agentID,
		"hostname": cfg.Server.Hostname,
	}).Info("backup agent started successfully")

	<-ctx.Done()

	logrus.Info("shutdown signal received, stopping...")
}
