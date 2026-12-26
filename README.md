# Go/SQL Test Server

Chirpy produces a local mock-Twitter server with basic authentication and
authorization functionality. It was created following Boot.dev's "Learning
HTTP Servers in Go" course, which relies on a PostgreSQL database.

This repo is for educational purposes only.

Chirpy will work on Linux, macOS, or Windows via
[WSL](https://learn.microsoft.com/en-us/windows/wsl/install).

# Setup and Installation

Chirpy requires Go version 1.27.2 or later and PostgreSQL 18.6 or later. If you
don't already use Go, follow [the instructions for installing
it](https://go.dev/doc/install) on your operating system. Afterward, you will
need to:

- setup the database using PostgreSQL
- prepare your .env file
- build the binary on your machine
- start the server from the command line

## PostgreSQL Download and Installation

Debian and WSL users should follow the PostgreSQL installation instructions
[from Microsoft](https://learn.microsoft.com/en-us/windows/wsl/tutorials/wsl-database#install-postgresql).

macOS users can install Postgres using [brew](https://brew.sh/):

```bash
brew install postgresql@18
```

Fedora users will want to follow the installation instructions on [Fedora
Docs](https://docs.fedoraproject.org/en-US/quick-docs/postgresql/).

Check that you downloaded and successfully installed the correct version by running `psql --version` from your terminal.

On Linux/WSL, you need to set a system-level password:

```bash
sudo passwd postgres
```

## PostgreSQL Setup

Once installed, start the PostgreSQL server:
- on Linux/WSL: `sudo service postgresql start`
- on Mac: `brew services start postgresql@18`

Connect to the server using `psql`, which comes bundled with your PostgreSQL installation:
- on Linux/WSL: `sudo -u postgres psql`
- on Mac: `psql postgres`

Create a new database called 'chirpy'. These instructions assume that is the
name you will use for the database. If you decide on a different one, replace all uses of the
term 'chirpy'  with your choice:

```sql
CREATE DATABASE chirpy;
```

Then connect to the database with `\c chirpy`. If you see a `chirpy=#` prompt, the server is ready.

On Linux/WSL, you will need to set a user password in addition to your
system-level password. Since the server runs locally, keep it simple. From the
`chirpy=#` prompt:

```sql
ALTER USER postgres PASSWORD 'postgres';
```

Type `exit` to leave the `psql` shell.

## Creating an .env file

Chirpy assumes the existence of an .env file for important variables and
secrets. This file is not included in the repo for obvious reasons. If you use
git, be sure to add the .env file to your .gitignore file.

The .env should define four variables:

1) DB_URL. The precise formulation depends on which OS you use, but on Fedora
this is most likely
`DB_URL="postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable"`
2) PLATFORM. This should be set as `PLATFORM="dev"`
3) SECRET. Generate using `openssl rand -base64 64`. Set the resulting
string to the SECRET variable: `SECRET="secret string goes here"`
4) POLKA_KEY. This is a fictional API key provided by a fictional payment
provider. For the purposes of the tutorial, this was set as
`POLKA_KEY="f271c81ff7084ee5b99a5091b42d486eE"`

## Clone the Repository

Choose where you would like to store Chirpy. I tend to clone repositories to
`~/src`, but `~/repos` or any other folder works:

```bash
git clone https://github.com/BooperDCSS/chirpy
```

This will create a folder for the project, e.g., `~/src/chirpy`.

## Migrate the Database

Install [Goose](https://github.com/pressly/goose):

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Run `goose -version` from your terminal to ensure installation was
successful. If you get a version number back, you're set.

Change your directory to `chirpy/sql/schema` and migrate the
database:

```bash
goose postgres "postgres://postgres:postgres@localhost:5432/chirpy" up
```

You should see the message `goose: successfully migrated database to version:
5`. You are now ready to use Chirpy.

# Running and Using Chirpy

Chirpy is a server with limited functionality based on Boot.Dev's tutorial. You
could run `go build` or `go install` from the project's root directory. The
former builds an executable file in the project's root directory, the latter
builds an executable in the GOBIN directory, which means you can run it from
anywhere in your system.

I recommend `go run .` instead. This will open a local server on port 8080,
which is all you need to test the repository's functionality. Each of the
following endpoints allows for different URL requests. A couple return web
pages, but most interact with the PostgreSQL database and illustrate different
fundamentals for server architecture.

## `http://localhost:8080/app`

Accepts:
- GET

Returns the `index.html` file from the root of the project. Pretend this is
where you would log into Chirpy.

## `/admin/metrics`

Accepts:
- GET

Chirpy counts the number of visits to each of its pages, providing a total at
the `metrics` endpoint. Pretend this is where admin would get dashboard
information about activity on Chirpy.

## `/admin/reset`

Accepts:
- POST

Resets the visitor count provided at `/admin/metrics`

## `/api/chirps/{optional Chirp ID}`

Accepts:
- GET
- POST
- DELETE

A raw GET request to `/api/chirps` will return all messages stored in Chirpy's
database. If you have a lot of these, using GET on this endpoint could become
messy.

A GET request with the optional Chirp ID will return JSON including that Chirp
ID, along with the body of the message, the associated user ID, and date/time
data.

POST requests are user-level requests. They require that a user already exist
and have logged in, and that the request include a valid bearer authorization
token in the form `Authorization: Bearer <token>` (supplied via an
[Authorization
Header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Authorization). If
those conditions are met, sending JSON in the form `{"body":"message here"}`
will save the message to the PostgreSQL database along with the logged in user's
ID, date and time data, and an ID for the post itself. A simple JSON response
with that data is returned.

DELETE requests require reference to the Chirp ID in the URL itself:
`/api/chirps/{Chirp_ID}`. If a post with that ID exists and the user is
authorized to delete the post, Chirpy will return a 204 response. Otherwise,
Chirpy will return an error.

## `/api/healthz`

Accepts:
- GET

Returns a 200 response if the server is running as expected. If the server isn't
running, your browser will return the usual "unable to connect" error.

## `/api/login`

ACCEPTS:
- POST

POST requests must be sent as JSON in the form `{"email":"example@hello.com",
"password":"12345luggage"}`. If that email/password combination exists in the
database, Chirpy generates a JWT Access Token and a Refresh Token which are
returned along with a Chirpy subscription flag and other data as JSON. The
tokens are used for authenticating and authorizing the user at other Chirpy end
points.

Passwords are stored as a hash.
	
## `/api/polka/webhooks`

Accepts:
- POST

Uses the fake API key mentioned in the installation section. Intended as an end
point for a payment processor called Polka. When a user pays for "Chirpy Red,"
Polka sends JSON in the form `{"event": "event_type", "data": {"user_id":
"id_number"}}`. If the event is `user.upgraded` and the user ID exists in the
database, then a flag for Chirpy red is set, acknowleding the user as a paying memeber.

## `/api/refresh`

Accepts:
- POST

POST requests to `/api/refresh` will issue new access tokens to the user as long
as the appropriate refresh token is supplied via an authorization header in the
form `Authorization: Bearer <refresh-token>`. Because refresh tokens are issued
on a per-user basis, Chirpy recognizes which user needs a new token
automatically. If a refresh request is issued with an incorrect token (or
without a token at all), Chirpy will return an error, otherwise it responds with
the new token value via JSON.

## `/api/revoke`

Accepts:
- POST

POST requests at this endpoint require the same Authorization header as
`/api/refresh`, but these revoke access for the user who holds that refresh
token. This is obviously an admin endpoint meant to allow for the revocation of
a refresh token in cases where a user logs out or when a token is stolen.

## `/api/users`

Accepts
- POST
- PUT

This URL is intended for user creation and maintenance. POST requests must
include JSON in the form `{"email": "an@example.com", "password":
"correcthorse"}. Chirpy hashes the password using
[argon2id](https://pkg.go.dev/golang.org/x/crypto/argon2#hdr-Argon2id) and
returns a 201 responses with a user ID, date and time data, Chirpy Red status,
and the user's email as confirmation. Passwords must be at least 5 characters
long, but only the hashed version of the password is stored in the database.

PUT requests to the same URL allow users to change their email and password. The
request must be sent using the same JSON form as for POST requests, but Chirpy
uses authorization tokens to ensure the user should have the right to change
that information for their specific user ID.
