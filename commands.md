load env

```
Get-Content .env | ForEach-Object {                                              
   if ($_ -match '^\s*$' -or $_.StartsWith('#')) { return }
   $name, $value = $_.Split('=', 2)
   Set-Item -Path "Env:$($name.Trim())" -Value $value.Trim()
 }
```

test meter readings

```
curl.exe -s -w "\n%{http_code}" -X POST http://localhost:8080/v1/meter-readings -H "Content-Type: application/json" --data-binary "@good.json"
```

publish

```
docker compose exec mqtt mosquitto_sub -h localhost -t relay/meter-readings -v
```


subscribe
```
docker compose exec mqtt mosquitto_pub -h localhost -t relay/meter-readings -q 1 -m "a message"
```

debug
```
docker compose -f docker-compose.yml -f docker-compose.debug.yml up -d --build api
```


migrations
```
Get-Content .\migrations\0001_accounts.sql | docker compose exec -T postgres psql -U <user> -d <db>
```

psql
```
docker compose exec postgres psql -U relay -d relay -c "select name, value from counters;"
```