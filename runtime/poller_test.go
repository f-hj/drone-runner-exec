// Code generated automatically. DO NOT EDIT.

// Copyright 2019 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package runtime

import (
	"context"
	"testing"

	"github.com/drone/drone-go/drone"
	"github.com/drone/runner-go/client"
)

type panicClient struct {
	client.Client
}

func (c *panicClient) Request(context.Context, *client.Filter) (*drone.Stage, error) {
	return &drone.Stage{ID: 1, Name: "default"}, nil
}

func (c *panicClient) Accept(context.Context, *drone.Stage) error {
	panic("boom")
}

func TestPoll_RecoversFromPanic(t *testing.T) {
	c := new(panicClient)
	p := &Poller{
		Client: c,
		Filter: &client.Filter{},
		Runner: &Runner{Client: c},
	}
	err := p.poll(context.Background(), 1)
	if err == nil {
		t.Fatal("Expect an error after recovering from the panic")
	}
	if got, want := err.Error(), "panic while handling stage: boom"; got != want {
		t.Errorf("Got error %q, want %q", got, want)
	}
}

func TestPoll(t *testing.T) {
	t.Skip()
}

func TestPoll_NilStage(t *testing.T) {
	t.Skip()
}

func TestPoll_EmptyStage(t *testing.T) {
	t.Skip()
}

func TestPoll_RequestError(t *testing.T) {
	t.Skip()
}
