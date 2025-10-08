package mail

import (
	"fmt"
	"maps"
)

type MessageBuilder struct {
	to      []Recipient
	params  map[string]any
	subject string
}

func NewMessage() *MessageBuilder {
	return &MessageBuilder{
		params: make(map[string]any),
	}
}

func (m *MessageBuilder) To(email, name string) *MessageBuilder {
	m.to = append(m.to, Recipient{Email: email, Name: name})
	return m
}

func (m *MessageBuilder) Param(key string, value any) *MessageBuilder {
	m.params[key] = value
	return m
}

func (m *MessageBuilder) Params(params map[string]any) *MessageBuilder {
	maps.Copy(m.params, params)
	return m
}

func (m *MessageBuilder) Subject(subject string) *MessageBuilder {
	m.subject = subject
	return m
}

func (m *MessageBuilder) Build() BrevoMessageVersion {
	to := make([]BrevoEmail, 0, len(m.to))
	for _, r := range m.to {
		to = append(to, BrevoEmail{Email: r.Email, Name: r.Name})
	}
	return BrevoMessageVersion{
		To:      to,
		Params:  m.params,
		Subject: m.subject,
	}
}

type EmailBuilder struct {
	sender     Sender
	to         Recipient
	subject    string
	templateID int
	params     map[string]any
	messages   []MessageBuilder
}

func NewEmail() *EmailBuilder {
	return &EmailBuilder{
		params: make(map[string]any),
	}
}

func (b *EmailBuilder) Sender(email, name string) *EmailBuilder {
	b.sender = Sender{Email: email, Name: name}
	return b
}

func (b *EmailBuilder) To(email, name string) *EmailBuilder {
	b.to = Recipient{Email: email, Name: name}
	return b
}

func (b *EmailBuilder) TemplateID(id int) *EmailBuilder {
	b.templateID = id
	return b
}

func (b *EmailBuilder) Subject(subject string) *EmailBuilder {
	b.subject = subject
	return b
}

func (m *EmailBuilder) Param(key string, value any) *EmailBuilder {
	m.params[key] = value
	return m
}

func (m *EmailBuilder) Params(params map[string]any) *EmailBuilder {
	maps.Copy(m.params, params)
	return m
}

func (e *EmailBuilder) AddMessages(msgs ...*MessageBuilder) *EmailBuilder {
	for _, m := range msgs {
		e.messages = append(e.messages, *m)
	}
	return e
}

func (b *EmailBuilder) Build() (*BrevoEmailRequest, error) {
	if b.sender.Email == "" {
		return nil, fmt.Errorf("sender email is required")
	}
	if b.templateID <= 0 {
		return nil, fmt.Errorf("template ID is required")
	}

	if len(b.messages) > 0 && b.to.Email != "" {
		return nil, fmt.Errorf("cannot use both .To() and .AddMessage()")
	}

	// --- Single email mode ---
	if len(b.messages) == 0 {
		if b.to.Email == "" {
			return nil, fmt.Errorf("recipient email is required")
		}

		return &BrevoEmailRequest{
			Sender:     BrevoEmail{Email: b.sender.Email, Name: b.sender.Name},
			To:         []BrevoEmail{{Email: b.to.Email, Name: b.to.Name}},
			TemplateID: b.templateID,
			Subject:    b.subject,
			Params:     b.params,
		}, nil
	}

	// --- Batch email mode ---
	req := &BrevoEmailRequest{
		Sender:     BrevoEmail{Email: b.sender.Email, Name: b.sender.Name},
		TemplateID: b.templateID,
		Subject:    b.subject,
		Params:     b.params,
	}

	for _, msg := range b.messages {
		if len(msg.to) == 0 {
			return nil, fmt.Errorf("message version missing recipients")
		}
		req.MessageVersions = append(req.MessageVersions, msg.Build())
	}

	return req, nil
}
