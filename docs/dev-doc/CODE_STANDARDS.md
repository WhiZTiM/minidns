# Code standards

## Naming

- **Avoid generic names.** A name should say plainly what the function does, above all at package
  level, where the whole package shares it. A function that sends an HTTP GET is `httpGet`, not `get`
  or `requestList`.
- **Name functions that return a bool as a question**, starting with `is`, `are`, `has`, `should`,
  `can` or similar: `isHTTP(url)`, `shouldRetry(err)`, `canForward(query)`. Not `http(url)`,
  `retry(err)` or `checkQuery(query)`. The same goes for exported names, such as `IsBlocked`.
