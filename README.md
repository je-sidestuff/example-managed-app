# example-managed-app

This repository is a deliberately simple example of an app that is
managed through UFA (United Federation of Agents) interactions.

It is a smaller, Go-based counterpart to
[simple-flask-react-base](https://github.com/je-sidestuff/simple-flask-react-base):
fewer features, and Go instead of Python. Its purpose is only to
demonstrate how UFA interacts with a managed app; it is not meant
for production use.

Its management repository is
[example-managed-app-ufa-management](https://github.com/je-sidestuff/example-managed-app-ufa-management).

## What it is

A hello-world full stack, in Go with no dependencies beyond the standard library:

- `backend/`: an HTTP API on port **5710**. `POST /api/hello` gives a
  greeting and counts it, `GET /api/hello` reports the count,
  `POST`/`GET /api/goodbye` do the same for farewells,
  `GET /api/health` answers `ok`. State is in memory.
- `frontend/`: a server on port **3710** that serves one page, "Example
  Managed App", with **Say Hello** and **Say Goodbye** buttons, and proxies `/api` to the backend.

The ports differ from simple-flask-react-base's (3000/5000) so both can run on
one node. Override them with `FRONTEND_PORT` and `BACKEND_PORT`.

## Run

```sh
make build   # go build into bin/
make run     # backend in the background, frontend in the foreground
make test    # go test ./...
```

Then open <http://localhost:3710> and press **Say Hello** or **Say Goodbye**.

Temporary: **Apple**, **Pear** and **Banana** buttons (`/api/apple`, `/api/pear`,
`/api/banana`) exist only to test demo proposals and will be removed.
