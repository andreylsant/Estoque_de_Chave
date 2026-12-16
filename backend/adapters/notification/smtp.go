package notification

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type SMTPSender struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPSenderFromEnv() (*SMTPSender, error) {
	values := []string{
		strings.TrimSpace(os.Getenv("SMTP_HOST")),
		strings.TrimSpace(os.Getenv("SMTP_PORT")),
		strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		os.Getenv("SMTP_PASSWORD"),
		strings.TrimSpace(os.Getenv("SMTP_FROM")),
	}
	present := 0
	for _, value := range values {
		if value != "" {
			present++
		}
	}
	if present == 0 {
		return nil, nil
	}
	if present != len(values) {
		return nil, errors.New("configure SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD e SMTP_FROM juntos")
	}
	port, err := strconv.Atoi(values[1])
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("SMTP_PORT deve ser uma porta válida")
	}
	from, err := mail.ParseAddress(values[4])
	if err != nil || from.Address == "" {
		return nil, errors.New("SMTP_FROM inválido")
	}
	return &SMTPSender{
		host:     values[0],
		port:     values[1],
		username: values[2],
		password: values[3],
		from:     from.Address,
	}, nil
}

func (s *SMTPSender) SendPasswordReset(ctx context.Context, recipient, resetURL string) error {
	if s == nil {
		return errors.New("provedor SMTP não configurado")
	}
	to, err := mail.ParseAddress(recipient)
	if err != nil {
		return fmt.Errorf("destinatário inválido: %w", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.host, s.port))
	if err != nil {
		return fmt.Errorf("conectar ao provedor SMTP: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("definir prazo da conexão SMTP: %w", err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("iniciar sessão SMTP: %w", err)
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); !ok {
		return errors.New("o servidor SMTP não oferece STARTTLS")
	}
	if err := client.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
		return fmt.Errorf("negociar TLS com SMTP: %w", err)
	}
	if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
		return fmt.Errorf("autenticar no SMTP: %w", err)
	}
	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("definir remetente SMTP: %w", err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("definir destinatário SMTP: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("iniciar mensagem SMTP: %w", err)
	}
	message := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: Recuperação de senha KeyStock\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Use o link abaixo para redefinir sua senha. Ele expira em 1 hora e só pode ser usado uma vez:\r\n\r\n%s\r\n",
		s.from, to.Address, resetURL,
	)
	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("escrever mensagem SMTP: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("enviar mensagem SMTP: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("encerrar sessão SMTP: %w", err)
	}
	return nil
}
