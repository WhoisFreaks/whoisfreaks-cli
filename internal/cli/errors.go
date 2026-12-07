package cli

type UsageError struct{ Msg string }

func (e UsageError) Error() string { return e.Msg }

type RuntimeError struct{ Err error }

func (e RuntimeError) Error() string { return e.Err.Error() }

func (e RuntimeError) Unwrap() error { return e.Err }

func usagef(msg string) error { return UsageError{Msg: msg} }
