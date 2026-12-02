# embrr

Share a secret once. Text or a file is encrypted in your browser or terminal, stored on the server as bytes it cannot read, and deleted the moment it is opened.

* end-to-end encrypted with AES-256-GCM, the key never leaves the link
* one view, then it is gone, or it expires on its own
* single server binary with the web UI embedded
* CLI for scripts and CI
* in-memory or Redis storage

How the link, the encryption and the API work is in [docs/protocol.md](docs/protocol.md).

## License

[MIT](LICENSE). embrr is an independent implementation inspired by [Only Once Share](https://github.com/dhdtech/ooshare.io).
