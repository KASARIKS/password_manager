package marshalerrors_json

import "encoding/json"

func ErrorGreetingsJson(err error) []byte {
	jsonErr := errorJson{
		Message: err.Error(),
	}
	res, _ := json.Marshal(jsonErr)

	return res
}
