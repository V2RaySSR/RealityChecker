package core

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"RealityChecker/internal/types"
)

type testStage struct {
	name    string
	execute func(*types.PipelineContext) error
}

func (s testStage) Execute(ctx *types.PipelineContext) error { return s.execute(ctx) }
func (s testStage) CanEarlyExit() bool                       { return false }
func (s testStage) Priority() int                            { return 0 }
func (s testStage) Name() string                             { return s.name }

func TestExecuteNetworkStagesSequentiallyPreservesDependencies(t *testing.T) {
	var order []string
	pipelineCtx := &types.PipelineContext{
		Result: &types.DetectionResult{},
	}

	stages := []types.DetectionStage{
		testStage{name: "redirect", execute: func(ctx *types.PipelineContext) error {
			order = append(order, "redirect")
			ctx.Result.Network = &types.NetworkResult{FinalDomain: "example.com"}
			return nil
		}},
		testStage{name: "tls", execute: func(ctx *types.PipelineContext) error {
			order = append(order, "tls")
			if ctx.Result.Network == nil || ctx.Result.Network.FinalDomain != "example.com" {
				return errors.New("redirect result is unavailable")
			}
			ctx.Result.TLS = &types.TLSResult{SupportsTLS13: true}
			return nil
		}},
		testStage{name: "hot-website", execute: func(ctx *types.PipelineContext) error {
			order = append(order, "hot-website")
			if ctx.Result.TLS == nil || !ctx.Result.TLS.SupportsTLS13 {
				return errors.New("TLS result is unavailable")
			}
			return nil
		}},
	}

	(&Pipeline{}).executeNetworkStagesSequentially(context.Background(), pipelineCtx, stages)

	if pipelineCtx.Result.Error != nil {
		t.Fatalf("unexpected stage error: %v", pipelineCtx.Result.Error)
	}
	wantOrder := []string{"redirect", "tls", "hot-website"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("execution order = %v, want %v", order, wantOrder)
	}
}

func TestExecuteNetworkStagesSequentiallyRecoversPanic(t *testing.T) {
	continued := false
	pipelineCtx := &types.PipelineContext{
		Result: &types.DetectionResult{},
	}
	stages := []types.DetectionStage{
		testStage{name: "panic-stage", execute: func(*types.PipelineContext) error {
			panic("boom")
		}},
		testStage{name: "next-stage", execute: func(*types.PipelineContext) error {
			continued = true
			return nil
		}},
	}

	(&Pipeline{}).executeNetworkStagesSequentially(context.Background(), pipelineCtx, stages)

	if !continued {
		t.Fatal("pipeline did not continue after recovering a stage panic")
	}
	if pipelineCtx.Result.Error == nil || !strings.Contains(pipelineCtx.Result.Error.Error(), "panic-stage") {
		t.Fatalf("panic error = %v, want stage name", pipelineCtx.Result.Error)
	}
}
