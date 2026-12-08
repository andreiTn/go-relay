-- Full RLS proof as relay_current_account (no BYPASSRLS).
-- Prefer the individual paste commands in demo/demo-commands.md.
--
--   Get-Content .\data\rls-proof.sql |
--     docker compose exec -T -e PGPASSWORD=relay postgres psql -U relay_current_account -d relay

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
