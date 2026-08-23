// Package si provides the SI physical constants and unit conversions used
// throughout london-pen. Every value entering the London kernel is expressed
// in base SI units: metres, tesla, inverse cubic metres, kilograms, kelvin
// and ampere per square metre. Keeping a single system of units in one place
// prevents the classic "lambda in nanometres while mu0 in H/m" mismatch that
// silently shifts every computed profile by orders of magnitude.
//
// The package deliberately exposes only conversions that the kernel and the
// report formatter actually need. It does not try to be a general unit
// library; a missing conversion here is a compile-time error, not a silent
// runtime drift.
package si
