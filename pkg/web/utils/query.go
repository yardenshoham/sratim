package utils

import "net/url"

// BuildQueryParams creates URL query parameters for chains and theaters.
// Returns the query string with "?" prefix if parameters exist, or empty string if no parameters.
func BuildQueryParams(chains []string, theaters []string) string {
	queryParams := url.Values{}

	if len(chains) > 0 {
		for _, chain := range chains {
			queryParams.Add("chain", chain)
		}
	}

	if len(theaters) > 0 {
		for _, theater := range theaters {
			queryParams.Add("theater", theater)
		}
	}

	queryString := queryParams.Encode()
	if queryString != "" {
		return "?" + queryString
	}
	return ""
}
