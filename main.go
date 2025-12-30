package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/emersion/go-smtp"
)

/* =====================
   Config
===================== */

const (
	domain = "localhost"
)

/* =====================
   Types
===================== */

type Backend struct{}

type Session struct {
	from      string
	to        []string
	buf       bytes.Buffer
	sesClient *ses.Client
}

/* =====================
   SES Backend
===================== */

func getSesClient() (*ses.Client, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(os.Getenv("AWS_REGION")),
	)
	if err != nil {
		return nil, err
	}
	sesClient := ses.NewFromConfig(cfg)
	return sesClient, nil
}

/* =====================
   Backend
===================== */

func (b *Backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	client, err := getSesClient()
	if err != nil {
		panic(err)
	}
	return &Session{sesClient: client}, nil
}

/* =====================
   Session
===================== */

func (s *Session) Mail(from string, opts *smtp.MailOptions) error {
	s.from = from
	return nil
}

func (s *Session) Rcpt(to string, opts *smtp.RcptOptions) error {
	s.to = append(s.to, to)
	return nil
}

func (s *Session) Data(r io.Reader) error {
	_, err := io.Copy(&s.buf, r)
	if err != nil {
		return err
	}

	// fmt.Println("===================================")
	// fmt.Println("MAIL FROM:", s.from)
	// fmt.Println("RCPT TO :", s.to)
	// fmt.Println("DATA:")
	// fmt.Println(s.buf.String())
	// fmt.Println("===================================")

	email := &ses.SendRawEmailInput{
		RawMessage: &types.RawMessage{
			Data: s.buf.Bytes(),
		},
	}
	_, err = s.sesClient.SendRawEmail(context.Background(), email)
	if err != nil {
		log.Fatal("error for send email:", err)
		return err
	}

	return nil
}

func (s *Session) Reset() {
	s.buf.Reset()
	s.from = ""
	s.to = nil
}

func (s *Session) Logout() error {
	return nil
}

/* =====================
   Main
===================== */

func main() {

	if os.Getenv("AWS_ACCESS_KEY_ID") == "" || os.Getenv("AWS_SECRET_ACCESS_KEY") == "" || os.Getenv("AWS_REGION") == "" || os.Getenv("PORT") == "" {
		log.Println("Please set the env vars")
		os.Exit(3)
	}

	backend := &Backend{}

	server := smtp.NewServer(backend)
	server.Addr = fmt.Sprintf(":%s", os.Getenv("PORT"))
	server.Domain = domain
	server.AllowInsecureAuth = true

	log.Println("Anonymous SMTP server listening on :25")
	log.Fatal(server.ListenAndServe())
}
