package services

import (
	"context"
	"fmt"

	"github.com/der-api/internal/cache"
	"github.com/der-api/internal/models"
	"github.com/der-api/internal/repository"
	"github.com/rs/zerolog/log"
)

type PQMService struct {
	repo  *repository.PQMRepository
	redis *cache.Client
}

func New(repo *repository.PQMRepository) *PQMService {
	return &PQMService{repo: repo}
}

func NewWithRedis(repo *repository.PQMRepository, rc *cache.Client) *PQMService {
	return &PQMService{repo: repo, redis: rc}
}

// IsAsync returns true when Redis is wired in — callers may return HTTP 202.
func (s *PQMService) IsAsync() bool { return s.redis != nil }

// ensureDevice upserts the device in DB on first encounter, then caches it.
func (s *PQMService) ensureDevice(ctx context.Context, iedName, ldName, projectID string, contractID *string) error {
	deviceID := fmt.Sprintf("%s_%s", iedName, ldName)
	if s.redis != nil && s.redis.DeviceKnown(ctx, deviceID) {
		return nil
	}
	_, err := s.repo.UpsertDevice(ctx, iedName, ldName, projectID, contractID)
	if err != nil {
		return err
	}
	if s.redis != nil {
		s.redis.TouchDevice(ctx, deviceID)
	}
	return nil
}

// QueueIngest validates, ensures device exists, then enqueues via Redis stream.
// Falls back to synchronous IngestSCADAData when Redis is not configured.
func (s *PQMService) QueueIngest(ctx context.Context, req *models.SCADAIngestRequest) error {
	if s.redis == nil {
		return s.IngestSCADAData(ctx, req)
	}
	if err := s.ensureDevice(ctx, req.IEDName, req.LDName, req.ProjectID, req.ContractID); err != nil {
		return fmt.Errorf("ensure device: %w", err)
	}
	return s.redis.Publish(ctx, req.DataClass, req)
}

// QueueEvent validates, ensures device exists, then enqueues via Redis stream.
// Falls back to synchronous IngestEvent when Redis is not configured.
func (s *PQMService) QueueEvent(ctx context.Context, req *models.SCADAEventRequest) error {
	if s.redis == nil {
		return s.IngestEvent(ctx, req)
	}
	if err := s.ensureDevice(ctx, req.IEDName, req.LDName, req.ProjectID, req.ContractID); err != nil {
		return fmt.Errorf("ensure device: %w", err)
	}
	return s.redis.Publish(ctx, req.DataClass, req)
}

// IngestSCADAData processes a SCADA ingest request and routes it to the correct table
func (s *PQMService) IngestSCADAData(ctx context.Context, req *models.SCADAIngestRequest) error {
	dev, err := s.repo.UpsertDevice(ctx, req.IEDName, req.LDName, req.ProjectID, req.ContractID)
	if err != nil {
		return fmt.Errorf("upsert device: %w", err)
	}

	log.Debug().
		Str("device_id", dev.DeviceID).
		Str("data_class", req.DataClass).
		Time("timestamp", req.Timestamp).
		Msg("ingesting SCADA data")

	switch req.DataClass {
	case "MMXU":
		if req.MMXU == nil {
			return fmt.Errorf("MMXU payload is required for data_class=MMXU")
		}
		if err := s.repo.InsertMMXU(ctx, dev.DeviceID, req.Timestamp, req.MMXU); err != nil {
			return fmt.Errorf("insert MMXU: %w", err)
		}

	case "MSQI":
		if req.MSQI == nil {
			return fmt.Errorf("MSQI payload is required for data_class=MSQI")
		}
		if err := s.repo.InsertMSQI(ctx, dev.DeviceID, req.Timestamp, req.MSQI); err != nil {
			return fmt.Errorf("insert MSQI: %w", err)
		}

	case "MHAN":
		if req.MHAN == nil {
			return fmt.Errorf("MHAN payload is required for data_class=MHAN")
		}
		if err := s.repo.InsertMHAN(ctx, dev.DeviceID, req.Timestamp, req.MHAN); err != nil {
			return fmt.Errorf("insert MHAN: %w", err)
		}

	case "ENERGY":
		if req.Energy == nil {
			return fmt.Errorf("energy payload is required for data_class=ENERGY")
		}
		if err := s.repo.InsertEnergy(ctx, dev.DeviceID, req.Timestamp, req.Energy); err != nil {
			return fmt.Errorf("insert energy: %w", err)
		}

	case "MMET":
		if req.MMET == nil {
			return fmt.Errorf("mmet payload is required for data_class=MMET")
		}
		if err := s.repo.InsertMMET(ctx, dev.DeviceID, req.Timestamp, req.MMET); err != nil {
			return fmt.Errorf("insert MMET: %w", err)
		}

	default:
		return fmt.Errorf("unsupported data_class: %s", req.DataClass)
	}

	return nil
}

// IngestEvent processes a SCADA event request (XCBR, DPST)
func (s *PQMService) IngestEvent(ctx context.Context, req *models.SCADAEventRequest) error {
	dev, err := s.repo.UpsertDevice(ctx, req.IEDName, req.LDName, req.ProjectID, req.ContractID)
	if err != nil {
		return fmt.Errorf("upsert device: %w", err)
	}

	log.Debug().
		Str("device_id", dev.DeviceID).
		Str("data_class", req.DataClass).
		Time("timestamp", req.Timestamp).
		Msg("ingesting SCADA event")

	switch req.DataClass {
	case "XCBR":
		if req.XCBR == nil {
			return fmt.Errorf("xcbr payload is required for data_class=XCBR")
		}
		if err := s.repo.InsertXCBR(ctx, dev.DeviceID, req.Timestamp, req.XCBR); err != nil {
			return fmt.Errorf("insert XCBR: %w", err)
		}
	case "DPST":
		if req.DPST == nil {
			return fmt.Errorf("dpst payload is required for data_class=DPST")
		}
		if err := s.repo.InsertDPST(ctx, dev.DeviceID, req.Timestamp, req.DPST); err != nil {
			return fmt.Errorf("insert DPST: %w", err)
		}
	default:
		return fmt.Errorf("unsupported event data_class: %s", req.DataClass)
	}
	return nil
}

func (s *PQMService) UpsertProtection(ctx context.Context, deviceID string, req *models.ProtectionSettingsRequest) error {
	if req.PTOC == nil {
		return fmt.Errorf("ptoc payload is required")
	}
	dev, err := s.repo.GetDevice(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("device not found: %w", err)
	}
	return s.repo.UpsertProtection(ctx, dev.DeviceID, req.PTOC)
}

func (s *PQMService) GetProtection(ctx context.Context, deviceID string) ([]models.PTOCSettings, error) {
	return s.repo.GetProtection(ctx, deviceID)
}

func (s *PQMService) ListDevices(ctx context.Context) ([]models.PQMDevice, error) {
	return s.repo.ListDevices(ctx)
}

func (s *PQMService) GetDevice(ctx context.Context, deviceID string) (*models.PQMDevice, error) {
	return s.repo.GetDevice(ctx, deviceID)
}

func (s *PQMService) QueryMMXU(ctx context.Context, f models.TimeRangeFilter) ([]models.MMXUMeasurement, int, error) {
	return s.repo.QueryMMXU(ctx, f)
}

func (s *PQMService) QueryMSQI(ctx context.Context, f models.TimeRangeFilter) ([]models.MSQIMeasurement, int, error) {
	return s.repo.QueryMSQI(ctx, f)
}

func (s *PQMService) QueryMHAN(ctx context.Context, f models.TimeRangeFilter) ([]models.MHANMeasurement, int, error) {
	return s.repo.QueryMHAN(ctx, f)
}

func (s *PQMService) QueryEnergy(ctx context.Context, f models.TimeRangeFilter) ([]models.EnergyMeasurement, int, error) {
	return s.repo.QueryEnergy(ctx, f)
}

func (s *PQMService) QueryMMET(ctx context.Context, f models.TimeRangeFilter) ([]models.MMETMeasurement, int, error) {
	return s.repo.QueryMMET(ctx, f)
}

func (s *PQMService) QueryXCBR(ctx context.Context, f models.TimeRangeFilter) ([]models.XCBREvent, int, error) {
	return s.repo.QueryXCBR(ctx, f)
}

func (s *PQMService) QueryDPST(ctx context.Context, f models.TimeRangeFilter) ([]models.DPSTEvent, int, error) {
	return s.repo.QueryDPST(ctx, f)
}
