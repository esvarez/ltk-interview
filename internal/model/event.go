package model

import (
	"context"
	"github.com/esvarez/interview-rest/internal/entity"
	"github.com/google/uuid"
	"time"
)

type EventModelInterface interface {
	CreateEvent(ctx context.Context, event *entity.Event)
}

type EventModel struct {
}

func (e *EventModel) CreateEvent(ctx context.Context, event *entity.Event) (*entity.Event, error) {
	event.Id = uuid.New().String()
	event.CreatedAt = time.Now().String()

	// Create event
	return nil, nil
}
