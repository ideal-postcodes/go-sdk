<img src="https://docs.ideal-postcodes.co.uk/img/sdks/go.webp" alt="" width="72">

# Ideal Postcodes Go SDK

Typed calls to the Ideal Postcodes API, on the standard library alone. Go 1.26 or later.

```bash
go get go.ideal-postcodes.co.uk/sdk
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	idealpostcodes "go.ideal-postcodes.co.uk/sdk"
)

func main() {
	ctx := context.Background()
	client := idealpostcodes.NewClient("ak_test")

	lookup, err := client.Postcodes(ctx, "BR8 7RE", nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, address := range lookup.Result {
		fmt.Printf("%s, %s, %s\n", address.Line1, address.PostTown, address.Postcode)
	}

	suggestions, err := client.FindAddress(ctx, &idealpostcodes.FindAddressParams{Query: "9 Malyons Road"})
	if err != nil {
		log.Fatal(err)
	}
	for _, hit := range suggestions.Result.Hits {
		if s := hit.AsUkAddressSuggestion(); s != nil {
			fmt.Println(s.Suggestion)
		}
	}
}
```

Each API operation is one method on the client, named from its operation ID, such as `Postcodes()`, `AddressCleanse()` or `KeyUsage()`. Every method takes a `context.Context` first, then path parameters and required query parameters as strings, then a body struct where the operation has one and a `*Params` struct for optional query parameters, or nil. Response fields the API may leave out or send as null are pointers, a field that holds one of several shapes has `As<Variant>()` accessors, and `RawJSON()` returns the body as received.

An HTTP error returns `*idealpostcodes.APIError`, with the HTTP status and the API error code:

```go
if apiErr, ok := errors.AsType[*idealpostcodes.APIError](err); ok && apiErr.Code == 4040 {
	fmt.Println("Postcode not found")
}
```

Key, licensee and configuration operations need your Management Key: pass `idealpostcodes.WithManagementKey(...)` to `NewClient`. Keep it on your server.

[Documentation](https://docs.ideal-postcodes.co.uk/docs/sdks/go) covers setup, postcode and UPRN lookup, autocomplete, address cleanse, email and phone validation, keys, licensees, responses, errors and a reference page for every operation. Coding agents can install the `ideal-postcodes-go-sdk` skill with `npx skills add ideal-postcodes/skills`.

## License

SEE LICENSE IN LICENSE
