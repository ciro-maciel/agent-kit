package ciromaciel

import (
	"context"
	"errors"
	"testing"
)

func TestSandboxAnswersEveryPost(t *testing.T) {
	api := New(WithSandbox())
	empty := map[string]any{}
	for name, call := range map[string]func(context.Context, any, any) error{
		"password": api.CreatePassword, "timezones": api.CompareTimezones, "chart": api.CreateChart,
		"favicon": api.CreateFavicon, "background": api.CreateBackground, "mindmap": api.CreateMindmap,
		"markdown": api.ConvertPageToMarkdown, "speech": api.CreateSpeech, "batch": api.RunBatch,
	} {
		var out map[string]any
		if err := call(context.Background(), empty, &out); err != nil || len(out) == 0 {
			t.Errorf("%s: %v %v", name, out, err)
		}
	}
}

func TestRefusedCallSaysWhatToDo(t *testing.T) {
	err := New().ConvertPageToMarkdown(context.Background(), map[string]any{}, nil)
	var refused *Error
	if !errors.As(err, &refused) || refused.Status != 400 || refused.Code != "invalid_input" || refused.Resolution == "" {
		t.Fatalf("got %v", err)
	}
}

func TestKeyedClientReadsItsUse(t *testing.T) {
	api := New(WithKey())
	var out map[string]any
	if err := api.GetUsage(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	first := api.token
	if err := api.GetUsage(context.Background(), &out); err != nil || api.token != first {
		t.Fatalf("the token was not reused: %v", err)
	}
}
