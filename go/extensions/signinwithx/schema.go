package signinwithx

// Schema returns the JSON Schema for validating SIWX client payloads.
func Schema() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"domain": map[string]any{
				"type": "string",
			},
			"address": map[string]any{
				"type": "string",
			},
			"statement": map[string]any{
				"type": "string",
			},
			"uri": map[string]any{
				"type":   "string",
				"format": "uri",
			},
			"version": map[string]any{
				"type": "string",
			},
			"chainId": map[string]any{
				"type": "string",
			},
			"type": map[string]any{
				"type": "string",
			},
			"nonce": map[string]any{
				"type": "string",
			},
			"issuedAt": map[string]any{
				"type":   "string",
				"format": "date-time",
			},
			"expirationTime": map[string]any{
				"type":   "string",
				"format": "date-time",
			},
			"notBefore": map[string]any{
				"type":   "string",
				"format": "date-time",
			},
			"requestId": map[string]any{
				"type": "string",
			},
			"resources": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":   "string",
					"format": "uri",
				},
			},
			"signature": map[string]any{
				"type": "string",
			},
		},
		"required": []string{
			"domain",
			"address",
			"uri",
			"version",
			"chainId",
			"type",
			"nonce",
			"issuedAt",
			"signature",
		},
	}
}
