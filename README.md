# csite — Grace Chapel brochure site (draft)

A simple church brochure website: a small Go server that serves server-rendered
HTML pages and static assets. There is no database, no auth, and no server-side
form handling. Form submissions, sermon "watch" buttons, and event calendar
buttons are simulated in the browser (`web/static/js/site.js`).

Content is placeholder copy — church name, address, service times, staff names,
sermon titles, and event dates all need to be replaced with real information.

## Run

```sh
go run .            # listens on :8080
go run . -addr :9000
```

Open http://localhost:8080.

## Test

```sh
go test ./...
```

## Layout

```
main.go                     Go server: routing, templates, middleware, shutdown
main_test.go                httptest coverage for pages, headers, static, 404
web/templates/base.html     Shared layout: header, nav, footer, modal, prayer form template
web/templates/*.html        One file per page, each defines a "content" block
web/static/css/site.css     All styles. Design tokens live at the top of the file.
web/static/js/site.js       Simulated interactions: mobile nav, modal, forms, toasts
```

Pages are registered in the `pages` map in `main.go`; each entry maps a URL path
to a template file and page title/description. Adding a page means adding a
template that defines `{{define "content"}}` and a `pages` entry.

## Notes

- All assets are embedded in the binary with `go:embed`, so the built binary is
  self-contained.
- A conservative Content-Security-Policy is set (`'self'` only). Keep scripts
  and styles in the external files; inline `<script>` or `style=""` will be
  blocked.
- Static assets get `Cache-Control: public, max-age=3600`.
- Graceful shutdown on SIGINT/SIGTERM. `GET /healthz` returns `ok`.
- No external dependencies.
