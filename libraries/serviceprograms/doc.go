// Package serviceprograms keeps the newest attested program of a service on the device. A program
// is kept when its verified provenance names the build workflow of that service on the release
// branch, it was attested after the program that is kept and after the oldest accepted time, and
// its build is not withdrawn. The kept program is runnable while its build is not withdrawn.
package serviceprograms
