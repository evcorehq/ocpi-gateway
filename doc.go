// Package ocpigateway carries every OCPI request between the EVCore OCPI
// engine and other parties, in both directions.
//
// The gateway is the only part of the engine that talks to other parties:
//
//   - For a request that comes in, it checks the credentials token with the
//     core, finds the module by the path, and forwards the request with the
//     party headers of [github.com/evcorehq/ocpi-contract].
//   - For a request that goes out, it takes the request of a module, gets the
//     token of the target party from the core, adds it and sends the request.
//
// A module never sees a token. The gateway never reads or changes the body of
// a request.
//
// # Status
//
// This package exports nothing yet. The gateway comes with milestone M3. Today
// the module holds only its tooling.
package ocpigateway
