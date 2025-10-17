package services

import (
	"context"
	"github.com/esvarez/interview-rest/internal/entity"
	"github.com/esvarez/interview-rest/internal/model"
)

type EventServiceInterface interface {
	CreateService(ctx context.Context, event *entity.CreateEventRequest) (*entity.Event, error)
	GetEvent(ctx context.Context, id string) (*entity.Event, error)
	ListEvents(ctx context.Context) ([]*entity.Event, error)
}

type EventService struct {
	model model.EventModel
}

func (e *EventService) CreateService(ctx context.Context, event *entity.CreateEventRequest) (*entity.Event, error) {
	return e.model.CreateEvent(ctx, event.ToEvent())
}
func (e *EventService) GetEvent(ctx context.Context, id string) (*entity.Event, error) {
	return nil, nil
}

func (e *EventService) ListEvents(ctx context.Context) ([]*entity.Event, error) {
	return nil, nil
}
