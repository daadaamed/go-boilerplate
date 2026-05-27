package services

import (
	"context"
	eventservice "gitlab.com/heex/backend/protobuf-generated/go/event-service"
)

type EventServiceConfiguration func(u *EventServiceImpl) error

type EventService interface {
	GetEvent(ctx context.Context, ID, workspaceID string) (*eventservice.Event, error)
}

type EventServiceImpl struct {
	eventClient eventservice.EventServiceClient
}

func NewEventService(cfgs ...EventServiceConfiguration) *EventServiceImpl {
	s := new(EventServiceImpl)

	for _, cfg := range cfgs {
		err := cfg(s)
		if err != nil {
			panic(err)
		}
	}

	return s
}

func EventServiceWithEventServiceClient(ec eventservice.EventServiceClient) EventServiceConfiguration {
	return func(s *EventServiceImpl) error {
		s.eventClient = ec
		return nil
	}
}

func (e EventServiceImpl) GetEvent(ctx context.Context, ID, workspaceID string) (*eventservice.Event, error) {
	req := eventservice.GetEventParams{
		Id:          ID,
		WorkspaceId: workspaceID,
	}

	event, err := e.eventClient.GetEvent(ctx, &req)
	if err != nil {
		return nil, err
	}

	return event, nil
}
