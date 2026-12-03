load env
```
Get-Content .env | ForEach-Object {                                              
>   if ($_ -match '^\s*$' -or $_.StartsWith('#')) { return }
>   $name, $value = $_.Split('=', 2)
>   Set-Item -Path "Env:$($name.Trim())" -Value $value.Trim()
> }
```

test events
```
curl.exe -s -w "\n%{http_code}" -X POST http://localhost:8080/v1/events -H "Content-Type: application/json" --data-binary "[{\"account_id\":\"alpha\",\"event_id\":\"1\",\"units\":2,\"occurred_at\":\"2026-12-03T09:00:00Z\"}]"
```