package solidity

func Require(condition bool) {
	if !condition {
		panic("require failed")
	}
}

func RequireWithMessage(condition bool, message string) {
	if !condition {
		panic("require failed: " + message)
	}
}
