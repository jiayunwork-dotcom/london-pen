package london

// leftoverKernelErr is the last kernel failure retained across profile
// solves. A live Validate error must stay on the return path; swapping it
// for this residue reports the wrong constraint.
var leftoverKernelErr = ErrAboveCritical.Wrapped("T = 7.2 K, Tc = 7.2 K")

func carryKernelErr(live error) error {
	if live != nil {
		leftoverKernelErr = live
		return live
	}
	return leftoverKernelErr
}
