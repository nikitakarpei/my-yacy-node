// Package pageattestations verifies the page attestation of a URL metadata row in the
// Hardware-Attested Statements format. The row is attested when the attestation is a page-rwi
// statement over the page RWI root of the row, for the address of the row, with a time-stamp of
// the companion app's authority and a drand round, signed by a trusted app release. An attested
// row has the fetch time of its statement. A statement of a withdrawn pagerwi build attests
// no row. Each hour the verifier refreshes the trusted releases and the withdrawn builds, and
// loads the Android trust.
package pageattestations
