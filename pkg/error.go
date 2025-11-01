package pkg

type HttpError struct {
	Code    int
	Message string
	Detail  any
}

func (e HttpError) Error() string {
	return e.Message
}

func NewHttpError(code int, msg string, err error) error {
	var detail any
	if err != nil {
		detail = err.Error()
	}

	return &HttpError{
		Code:    code,
		Message: msg,
		Detail:  detail,
	}
}
