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
string to the SECRET variable: `SECRET="<content of openssl output>"
4) POLKA_KEY. This is a fictional API key provided by a fictional payment
provider. For the purposes of the tutorial, this was set as
`POLKA_KEY="f271c81ff7084ee5b99a5091b42d486eE"`
