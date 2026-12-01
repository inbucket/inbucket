![Build Status](https://github.com/inbucket/inbucket/actions/workflows/build-and-test.yml/badge.svg)
![Docker Image](https://github.com/inbucket/inbucket/actions/workflows/docker-build.yml/badge.svg)

# Inbucket

Inbucket is an email testing service; it will accept messages for any email
address and make them available via web, REST and POP3 interfaces.  Once
compiled, Inbucket does not have any external dependencies - HTTP, SMTP, POP3
and storage are all built in.

A Go client for the REST API is available in
`github.com/inbucket/inbucket/pkg/rest/client` - [Go API docs]

Read more at the [Inbucket Website]

> [!IMPORTANT]
> Inbucket is designed as a testing tool and is intentionally insecure by design.
> It does not include authentication or access controls and is not hardened
> against untrusted email content. Please run it only on trusted networks for
> email you control—do not expose it to the public internet or use it to host
> mail from untrusted sources.

![Screenshot](http://www.inbucket.org/images/inbucket-ss1.png "Viewing a message")


## Development Status

Inbucket is currently production quality: it is being used for real work.

Please see the [Change Log] and [Issues List] for more details.  If you'd like
to contribute code to the project check out [CONTRIBUTING.md].


## Docker

Inbucket has automated [Docker Image] builds via Docker Hub.  The `latest` tag
tracks our tagged releases, and `edge` tracks our potentially unstable
`main` branch.

Start the docker image by running:

```
docker run -d --name inbucket -p 127.0.0.1:9000:9000 -p 127.0.0.1:2500:2500 -p 127.0.0.1:1100:1100 inbucket/inbucket
```

Then point your browser to [localhost:9000](http://localhost:9000/)

## Building from Source

You will need functioning [Go] and [Node.js] installations for this to work.

```sh
git clone https://github.com/inbucket/inbucket.git
cd inbucket/ui
yarn install
yarn build
cd ..
go build ./cmd/inbucket
```

For more information on building and development flows, check out the
[Development Quickstart] page of our wiki.

### Configure and Launch

Inbucket reads its configuration from environment variables, but comes with
reasonable defaults built-in.  It should work on most Unix and OS X machines as
is.  Launch the daemon bound to localhost:

```sh
INBUCKET_SMTP_ADDR=127.0.0.1:2500 \
INBUCKET_POP3_ADDR=127.0.0.1:1100 \
INBUCKET_WEB_ADDR=127.0.0.1:9000 \
./inbucket
```

Without these overrides, Inbucket listens on all interfaces (`0.0.0.0`) on ports
2500 (SMTP), 1100 (POP3), and 9000 (web).  With the command above, the SMTP
server will be listening on `127.0.0.1:2500` and the web interface will be
available at [localhost:9000](http://localhost:9000/).

See doc/[config.md] for more information on configuring Inbucket, but you will
likely find the [Configurator] tool the easiest way to generate a configuration.


## About

Inbucket is written in [Go] and [Elm].

Inbucket is open source software released under the MIT License.  The latest
version can be found at https://github.com/inbucket/inbucket

[Build Status]:           https://travis-ci.org/inbucket/inbucket
[Change Log]:             https://github.com/inbucket/inbucket/blob/main/CHANGELOG.md
[config.md]:              https://github.com/inbucket/inbucket/blob/main/doc/config.md
[Configurator]:           https://www.inbucket.org/configurator/
[CONTRIBUTING.md]:        https://github.com/inbucket/inbucket/blob/main/CONTRIBUTING.md
[Development Quickstart]: https://github.com/inbucket/inbucket/wiki/Development-Quickstart
[Docker Image]:           https://inbucket.org/packages/docker.html
[Elm]:                    https://elm-lang.org/
[From Source]:            https://www.inbucket.org/installation/from-source.html
[Go]:                     https://golang.org/
[Go API docs]:            https://pkg.go.dev/github.com/inbucket/inbucket/pkg/rest/client
[Homebrew]:               http://brew.sh/
[Homebrew Tap]:           https://github.com/inbucket/homebrew-inbucket
[Inbucket Website]:       https://www.inbucket.org/
[Issues List]:            https://github.com/inbucket/inbucket/issues?state=open
[Node.js]:                https://nodejs.org/en/
