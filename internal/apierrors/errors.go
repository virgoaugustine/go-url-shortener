package apierrors

type APIError struct {
	Code    int    `json:"status_code"`
	Message string `json:"msg"`
	Err     error  `json:"-"`
}

func (a APIError) Error() string {
	return a.Message
}

func NewAPIError(code int, msg string, err error) *APIError {
	return &APIError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}
