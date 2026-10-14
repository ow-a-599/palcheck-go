# palcheck-go

`palcheck` is a small Go utility for testing palindrome candidates after case folding and removal of punctuation and whitespace. It reports the normalized text and a boolean decision for each command-line argument.

The same check is available over HTTP for scripted use. Start the service with `-http :8080` and POST JSON such as `{"text":"A man, a plan, a canal: Panama"}` to `/check`.

```sh
go run . a-man-a-plan
```

Expected output:

```text
amanaplan	false
```
