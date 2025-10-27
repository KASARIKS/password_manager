// This package wraps marshaling errors in json
package marshalerrors_json

type errorJson struct {
	Message string `json:"message"`
}
