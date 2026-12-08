-- Prove account isolation as relay_current_account (no BYPASSRLS).
-- Run after migrations and role passwords are set, with some readings stored:
--
--   Get-Content .\data\rls-proof.sql |
--     docker compose exec -T -e PGPASSWORD=$env:RELAY_CURRENT_ACCOUNT_PASSWORD postgres `
--       psql -U relay_current_account -d $env:POSTGRES_DB

\echo '--- no account set: should be empty ---'
select account_id, meter_reading_id, units from meter_readings order by account_id, meter_reading_id;

\echo '--- harbor-cafe only ---'
select set_config('app.current_account', 'harbor-cafe', false);
select account_id, meter_reading_id, units from meter_readings order by meter_reading_id;

\echo '--- ridge-clinic only ---'
select set_config('app.current_account', 'ridge-clinic', false);
select account_id, meter_reading_id, units from meter_readings order by meter_reading_id;

\echo '--- statements follow the same setting ---'
select id, account_id, status from statements order by account_id, id;
