/*
Package assert provide assertions functions. Only
exists in debug mode
*/
package assert

func That(condition bool, message string) {
	if !condition {
		panic("assertion failed: " + message)
	}
}
