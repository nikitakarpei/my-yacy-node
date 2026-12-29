// Package trustedserviceprograms keeps the newest trusted program of a service on the device. A
// program is trusted when its verified provenance names the build workflow of that service on the
// release branch, it was built after the kept program and after the oldest accepted time, and it
// is not denied. The build time is the time of its attestation. The kept program is runnable
// while it is not denied.
package trustedserviceprograms
