# Add an endpoint to the API

[RFC 0008](../rfc/0008-api-design.md) is the contract. This page says how the code follows it.

- `app/api/models`: the JSON types. Plain data, without HTTP, so that any package can import it.
- `app/api`: what every endpoint shares, such as errors, headers, signing in and the middleware.
- `app/router/routes.go`: the one table of all routes.

## Steps

1. Describe the operation in `app/api/openapi/openapi.yaml`, as in [the description of the API](API_DESCRIPTION.md).
2. Add its request and response types to `app/api/models`.
3. Write the handler.
4. Add a route to `apiRoutes` in `app/router/routes.go`.
5. Test it with `httptest`, with the errors and the roles.

## The route

```go
{
	Method:              http.MethodPut,
	Path:                "/dns/zones/{zone}", // As in the description, without /api/v1.
	Handler:             zones.putZone,
	Role:                api.RoleEditor,
	IsWrite:             true,
	NeedsIdempotencyKey: true,
	TakesIfMatch:        true,
},
```

| Field | Meaning |
| --- | --- |
| `IsPublic` or `Role` | Exactly one of them. A route with neither stops the server at start, so none is open by mistake |
| `IsWrite` | It changes something. Required for `PUT`, `PATCH` and `DELETE`. A `POST` that only reads, such as a lookup, leaves it out |
| `NeedsIdempotencyKey` | Refuses the write without `Idempotency-Key` |
| `TakesIfMatch` | The handler calls `api.CheckIfMatch`. Other writes refuse the header instead of ignoring it |
| `ServedBy` | The primary, unless it says otherwise. `ServedByReceiver` is for what must work without a primary |
| `MaxBodySize` | Another limit than 512 KiB |

## The handler

It answers, or returns an error and writes nothing.

```go
func (z *zones) putZone(w http.ResponseWriter, req *http.Request) error {
	body, err := api.DecodeBody[models.Zone](req)
	if err != nil {
		return err
	}
	if body.TTL < minTTL {
		return api.NewValidationError(models.Problem{Field: "ttl", Message: "Must be at least 5 seconds."})
	}
	// In one transaction: look for the Idempotency-Key again, call api.CheckIfMatch, make the change, store the key.
	saved, changeset, err := z.save(req.Context(), req.PathValue("zone"), body)
	if err != nil {
		return err
	}
	api.SetETag(w, saved.Version)
	return api.WriteChange(w, req, saved, changeset)
}
```

- **Body.** `DecodeBody` refuses unknown fields, a field that appears twice, anything after the JSON, and an empty body. It
  does not see that a field is missing: use a pointer where that differs from zero.
- **Answer.** `WriteData` for a read, `WriteList` for a page of a list, `WriteChange` for a write and `WriteFanOut` for
  data from several nodes. They add the envelope.
- **Context.** `api.RequestHeaders`, `api.RequestIdentity` and `api.RequestID` read what the middleware found.

## Errors

Return an `*api.Error` for what the client should know: `NewValidationError`, `NewNotFoundError`, `NewInUseError`,
`NewInvalidRequestError`, or `NewError` with any code of `models`. `errorCodes` in `app/api/errors.go` gives each code its
status and says whether a retry can help.

Any other error is logged with the request ID, and the client gets `internal_error` without the reason. So wrap errors
for the log with `fmt.Errorf`, and never put the text of one into the message of an `*api.Error`. A panic ends the same way.

If the answer has already begun, the connection is cut, because the client would take a part for the whole.

## What happens before the handler

```mermaid
flowchart TD
    req["Request under /api/"] --> id["Request ID"] --> log["Log"] --> rec["Recover from a panic"] --> site["Host and Origin"]
    site --> known{"Is there a route?"}
    known -- "no" --> unknown["404 or 405"]
    known -- "yes" --> size["Limit the body"] --> headers["Check the headers"] --> node["X-Host: choose the node"]
    node --> auth["Sign in"] --> role["Role"] --> csrf["X-CSRF-Token"] --> idem["Idempotency-Key"] --> handler["Handler"]
```

`commonSteps` and `routeSteps` in `app/api/middleware.go` fix this order and give the reason for each place. The node is
chosen before signing in, because RFC 0008 has the node that answers check the session itself.

The checks of the headers, all in `app/api/headers.go` and `etag.go`:

| Header | Accepted |
| --- | --- |
| `X-Host` | `primary`, `self`, or 1 to 253 letters, digits and `-._`, with a letter or digit at both ends |
| `Idempotency-Key` | 1 to 128 letters, digits and `-_.:` |
| `If-Match` | `*`, or up to 16 entity tags in 1024 bytes. A weak tag never matches |
| `Authorization` | `Bearer` and a token of up to 512 characters |
| `X-CSRF-Token` | Up to 512 characters, as in a bearer token |
| `X-Request-Id` | Ignored. The server always makes its own |

The log has the pattern of the route, not the path. It never has headers, the query or the body, because those can hold
secrets and the names that somebody looks up. Keep it that way in handlers. Writes and answers from 500 on are logged at
info. Reads that worked and refused requests are only logged at debug, because the UI asks every few seconds.

## What is still a stub

| Stub | Until it is replaced | Replaced by |
| --- | --- | --- |
| `refusingAuthenticator` | Everybody gets 401, except on public routes | Sessions and API tokens, [RFC 0013](../rfc/0013-administration.md) |
| `InsecureDevAuthenticator` | Everybody is root, only with `--dev` and only on loopback addresses | Nothing. Remove it when people can sign in |
| `refusingCSRFVerifier` | Every write with a session cookie gets 403 | A check against the session |
| `forgetfulIdempotencyStore` | **It lets requests through: a retry is applied twice** | A lookup in the journal of `cluster.db` |
| `routeToNode` | A request for another node gets `node_unreachable` | The relay over the cluster link, [RFC 0005](../rfc/0005-clustering-design.md) |

A halted cluster and the limit on logins have no step yet. The first belongs after the role, and the limit
in the handler of the login, which knows the user.

With `--cluster-peer` there is no primary yet, so a request without `X-Host: self` gets `no_primary`.
