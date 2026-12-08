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
Get-ChildItem .\migrations\*.sql | Sort-Object Name | ForEach-Object {
  Get-Content $_.FullName | docker compose exec -T postgres psql -U $env:POSTGRES_USER -d $env:POSTGRES_DB
}

docker compose exec -T postgres `
  psql -U $env:POSTGRES_USER -d $env:POSTGRES_DB `
  -c "alter role relay_all_accounts password '$env:RELAY_ALL_ACCOUNTS_PASSWORD'; alter role relay_current_account password '$env:RELAY_CURRENT_ACCOUNT_PASSWORD';"
```

psql
```
docker compose exec postgres psql -U $env:POSTGRES_USER -d $env:POSTGRES_DB -c "select name, value from counters;"
```

rls proof — individual (local .env password `relay`)
```
docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay -c "select account_id, meter_reading_id, units from meter_readings order by account_id, meter_reading_id;"

docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay -c "select set_config('app.current_account', 'harbor-cafe', false); select account_id, meter_reading_id, units from meter_readings order by meter_reading_id;"

docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay -c "select set_config('app.current_account', 'ridge-clinic', false); select account_id, meter_reading_id, units from meter_readings order by meter_reading_id;"

docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay -c "select set_config('app.current_account', 'ridge-clinic', false); select id, account_id, status from statements order by id;"

docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_all_accounts -d relay -c "select account_id, meter_reading_id, units from meter_readings order by account_id, meter_reading_id;"
```

rls proof — full script
```
Get-Content .\data\rls-proof.sql | docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay
```