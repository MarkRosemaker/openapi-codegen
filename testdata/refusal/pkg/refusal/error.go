// This file is written by hand, not by the generator.
//
// The refusal type is passed to api.NewErrCustom, which takes an error, so the package author gives it an Error method.

package refusal

// Error implements error, so that a Notice can be returned as one.
func (e *Notice) Error() string { return e.Information + e.Note }
