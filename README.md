# CapOS APP example `HelloWorld`

This repository is a small but runnable CapOS application example.

It now demonstrates:
- a Web UI exposed through `network.service.http`
- a CPK `1.1` manifest
- frontend code that works behind the CapOS desktop proxy
- an optional `host.exec` example for reading host time through CapOS

## Repository Description

```text
.
├── bin
├── config.yaml
├── Dockerfile
├── go.mod
├── go.sum
├── handlers
│   └── handlers.go
├── main.go
├── Makefile
├── README.md
├── static
│   ├── css
│   │   └── style.css
│   └── js
│       └── script.js
└── templates
    └── index.html
```

## Notes

- The sample service listens on port `80` inside the container.
- The desktop entry for CapOS should use `network.service.http`, not `management`.
- `host.exec` is optional, but this sample includes a minimal demo endpoint at `/api/host-time`.
- Frontend API requests use relative URLs so the app can be embedded by the CapOS web desktop proxy.
- Healthcheck is disabled in this sample because the runtime image is `scratch`, so shell-based checks like `curl` are not available by default.

## Modification Steps

- Replace the Go app with your own application if needed.
- Update `config.yaml` to describe your CPK metadata.
- Run `make` in the project directory.
- Check the `bin` directory for the generated image tar files and `.cpk` package.

## License

Capp-HelloWorld is licensed under MIT License.
