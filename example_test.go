package idealpostcodes_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	idealpostcodes "go.ideal-postcodes.co.uk/sdk"
)

// A postcode the API does not know returns an APIError with code 4040, and
// the body suggests postcodes close to it.
func ExampleAPIError() {
	client := idealpostcodes.NewClient("ak_test")
	res, err := client.Postcodes(context.Background(), "BR8 7RV", nil)

	apiErr, isAPIErr := errors.AsType[*idealpostcodes.APIError](err)
	switch {
	case isAPIErr && apiErr.Code == 4040:
		var body struct {
			Suggestions []string `json:"suggestions"`
		}
		_ = json.Unmarshal(apiErr.Body, &body)
		fmt.Println("Postcode not found. Try:", body.Suggestions)
	case isAPIErr:
		fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
	case err != nil:
		log.Fatal(err)
	default:
		fmt.Println(len(res.Result), "addresses")
	}
}
