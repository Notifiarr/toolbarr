package starrs

import (
	"errors"

	"golift.io/starr"
)

// apiErrText prefers the Starr API error message when one is present.
func apiErrText(err error) string {
	if err == nil {
		return ""
	}

	if reqError, ok := errors.AsType[*starr.ReqError](err); ok {
		if reqError.Msg != "" {
			if reqError.Name != "" {
				return reqError.Name + ": " + reqError.Msg
			}

			return reqError.Msg
		}

		if text := reqError.Error(); text != "" {
			return text
		}
	}

	return err.Error()
}
