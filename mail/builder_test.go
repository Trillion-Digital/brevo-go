package mail_test

import (
	"fmt"
	"testing"

	"github.com/Trillion-Digital/brevo-go/mail"
)

func genParams() map[string]any {
	m := make(map[string]any)
	for i := 1; i <= 3; i++ {
		m[fmt.Sprintf("numero%d", i)] = i
	}
	return m
}

func TestSingleEmailBuild(t *testing.T) {
	email := mail.NewEmail().
		Sender("sender@example.com", "Sender").
		To("receiver@example.com", "Receiver").
		TemplateID(101).
		Subject("Hello").
		SetParam("key", "value")

	req, err := email.Build()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if req.TemplateID != 101 {
		t.Errorf("expected TemplateID=101, got %d", req.TemplateID)
	}
	if len(req.To) != 1 || req.To[0].Email != "receiver@example.com" {
		t.Errorf("expected 1 recipient 'receiver@example.com', got %+v", req.To)
	}
	if req.Subject != "Hello" {
		t.Errorf("expected subject 'Hello', got %q", req.Subject)
	}
	if val := req.Params["key"]; val != "value" {
		t.Errorf("expected param 'key=value', got %v", val)
	}
}

func TestEmailBuilderValidation(t *testing.T) {
	tests := []struct {
		name      string
		builder   *mail.EmailBuilder
		shouldErr bool
	}{
		{
			name: "missing sender",
			builder: mail.NewEmail().
				To("a@b.com", "Receiver").
				TemplateID(1),
			shouldErr: true,
		},
		{
			name: "missing recipient",
			builder: mail.NewEmail().
				Sender("s@b.com", "Sender").
				TemplateID(1),
			shouldErr: true,
		},
		{
			name: "missing template ID",
			builder: mail.NewEmail().
				Sender("a@b.com", "A").
				To("b@c.com", "B"),
			shouldErr: true,
		},
		{
			name: "batch missing recipients",
			builder: mail.NewEmail().
				Sender("sender@x.com", "Sender").
				TemplateID(1).
				AddMessages([]*mail.MessageBuilder{mail.NewMessage()}),
			shouldErr: true,
		},
		{
			name: "conflict between To() and AddMessages()",
			builder: mail.NewEmail().
				Sender("sender@x.com", "Sender").
				TemplateID(1).
				To("a@b.com", "Receiver").
				AddMessages([]*mail.MessageBuilder{mail.NewMessage().To("x@y.com", "X")}),
			shouldErr: true,
		},
		{
			name: "valid batch with empty params",
			builder: mail.NewEmail().
				Sender("sender@x.com", "Sender").
				TemplateID(123).
				AddMessages([]*mail.MessageBuilder{
					mail.NewMessage().To("a@b.com", "A").Params(map[string]any{}),
				}),
			shouldErr: false,
		},
		{
			name: "valid single email empty subject",
			builder: mail.NewEmail().
				Sender("a@b.com", "A").
				To("b@c.com", "B").
				TemplateID(101),
			shouldErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.builder.Build()
			if tt.shouldErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.shouldErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestBatchEmailBuild(t *testing.T) {
	msg1 := mail.NewMessage().
		To("a@b.com", "A").
		Params(genParams()).
		Subject("Sub1")

	msg2 := mail.NewMessage().
		To("c@d.com", "C").
		Params(genParams()).
		Subject("Sub2")

	email := mail.NewEmail().
		Sender("no-reply@x.com", "System").
		TemplateID(999).
		Subject("Default Subject").
		AddMessages([]*mail.MessageBuilder{msg1, msg2})

	req, err := email.Build()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(req.MessageVersions) != 2 {
		t.Fatalf("expected 2 message versions, got %d", len(req.MessageVersions))
	}
	if req.MessageVersions[1].Subject != "Sub2" {
		t.Errorf("expected Subject=Sub2, got %q", req.MessageVersions[1].Subject)
	}
}

func TestMultipleRecipientsInMessage(t *testing.T) {
	msg := mail.NewMessage().
		To("a@b.com", "A").
		To("c@d.com", "C").
		Params(genParams())

	email := mail.NewEmail().
		Sender("sender@x.com", "Sender").
		TemplateID(77).
		AddMessages([]*mail.MessageBuilder{msg})

	req, err := email.Build()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(req.MessageVersions) != 1 {
		t.Fatalf("expected 1 message version, got %d", len(req.MessageVersions))
	}
	if len(req.MessageVersions[0].To) != 2 {
		t.Errorf("expected 2 recipients, got %d", len(req.MessageVersions[0].To))
	}
}

func TestGlobalAndMessageParamsIndependence(t *testing.T) {
	msg := mail.NewMessage().
		To("b@c.com", "B").
		Params(map[string]any{"name": "Local"})

	email := mail.NewEmail().
		Sender("a@b.com", "A").
		TemplateID(1).
		SetParam("global", "yes").
		AddMessages([]*mail.MessageBuilder{msg})

	req, err := email.Build()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	mv := req.MessageVersions[0]
	if mv.Params["name"] != "Local" {
		t.Errorf("expected local param name=Local, got %+v", mv.Params)
	}
	if val, ok := req.Params["global"]; !ok || val != "yes" {
		t.Errorf("expected global param global=yes, got %+v", req.Params)
	}
}
