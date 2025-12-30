# SMTP-SES-RELAY

This go code contains a rudimentary SMTP-server go implementation using go-smtp <https://github.com/emersion/go-smtp>.

When you need to send Emails via SMTP, cause e.g. Keycloak only supports SMTP, and you are not allowed to connect to SMTP ports outside your environment you can use this as a relay from local SMTP traffic to to AWS SES API traffic.

*Be aware: There is no authentication or Signing implemented, just anonymous SMTP access. So refrain from giving public access to your relay.*

## Usage

1. Set environment variables and run ```go run main.go```
2. Use Dockerfile ```docker build -t smtp-ses-relay:latest --platform="linux/amd64" .```
3. Use k8s ```kubectl apply -f k8s-resource.yaml```, connections can be made to ```smtp-relay-service.<namespace>.svc:25```