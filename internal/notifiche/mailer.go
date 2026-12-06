package notifiche

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
)

// Mailer invia notifiche via email (registrazione, esito approvazione).
type Mailer interface {
	Invia(ctx context.Context, to, subject, body string) error
}

type smtpMailer struct {
	host, port, user, password, from string
}

// NewSMTPMailer costruisce un Mailer via SMTP diretto (net/smtp, libreria
// standard — gestisce già STARTTLS su porta 587 se il server la annuncia,
// il caso comune per Gmail/Mailtrap/Outlook: nessuna nuova dipendenza).
func NewSMTPMailer(host, port, user, password, from string) Mailer {
	return &smtpMailer{host: host, port: port, user: user, password: password, from: from}
}

func (m *smtpMailer) Invia(ctx context.Context, to, subject, body string) error {
	addr := m.host + ":" + m.port
	auth := smtp.PlainAuth("", m.user, m.password, m.host)
	msg := []byte("From: " + m.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" + body + "\r\n")

	if err := smtp.SendMail(addr, auth, m.user, []string{to}, msg); err != nil {
		return fmt.Errorf("Invia: %w", err)
	}
	return nil
}

// InviaAsync invia in una goroutine dedicata, senza bloccare il chiamante:
// un fallimento di invio email non deve mai far fallire la richiesta HTTP
// che l'ha originata (registrazione/approvazione restano valide anche se
// la notifica non parte). L'errore viene solo loggato, nessun retry — uso
// a bassa criticità per uno strumento di test.
func InviaAsync(mailer Mailer, to, subject, body string) {
	go func() {
		ctx := context.Background()
		if err := mailer.Invia(ctx, to, subject, body); err != nil {
			log.Printf("WARN invio email a %s fallito: %v", to, err)
		}
	}()
}
