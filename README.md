# Cloe

[![GitHub Action](https://img.shields.io/github/actions/workflow/status/cloe-lang/cloe/test.yaml?branch=main&style=flat-square)](https://github.com/cloe-lang/cloe/actions)
[![Coveralls](https://img.shields.io/coveralls/cloe-lang/cloe/master.svg?style=flat-square)](https://coveralls.io/github/cloe-lang/cloe)
[![License](https://img.shields.io/github/license/cloe-lang/cloe.svg?style=flat-square)](https://opensource.org/licenses/MIT)

<div align="center">
  <img src="https://raw.githubusercontent.com/cloe-lang/icon/master/spaced.png" alt="logo"/>
</div>

Cloe is the _timeless_ functional programming language.
It aims to be simple and practical.

## Features

- Functional programming
- Immutable data
- Lazy evaluation
- Implicit parallelism, concurrency, and reactivity

## Installation

```
go install github.com/cloe-lang/cloe/...@latest
```

Go 1.25+ is required.

## Documentation

[Here](https://cloe-lang.org).

## Examples

### Hello, world!

```
(print "Hello, world!")
```

### HTTP server

```
(import "http")

(def (handler request)
  ((@ request "respond") "Hello, world!"))

(let requests (http.getRequests ":8080"))

..(map handler requests)
```

See [features](features) directory for more examples.

## License

[MIT](LICENSE)
