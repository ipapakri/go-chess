package redisx

import (
	"context"
	"encoding/json"
)

type Publisher struct {
	client *Client
}

func NewPublisher(client *Client) *Publisher {
	return &Publisher{client: client}
}

func (p *Publisher) PublishEvent(ctx context.Context, channel string, event interface{}) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.client.Publish(ctx, channel, eventJSON)
}
