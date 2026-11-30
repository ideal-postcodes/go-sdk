// Package idealpostcodes is the Go client for the Ideal Postcodes API: UK
// postcode and address lookup, address autocomplete and cleanse, email and
// phone validation, and key management.
//
// Create a client with your API key and call one method per API operation:
//
//	client := idealpostcodes.NewClient("ak_test")
//	res, err := client.Postcodes(ctx, "BR8 7RE", nil)
//
// Guides and a page per method: https://docs.ideal-postcodes.co.uk/docs/sdks/go
package idealpostcodes
