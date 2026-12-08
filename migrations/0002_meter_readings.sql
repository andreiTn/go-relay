create table meter_readings (
    account_id text not null references accounts (id),
    meter_reading_id text not null,
    units integer not null check (units >= 1),
    occurred_at timestamptz not null,
    primary key (account_id, meter_reading_id)
);

alter table meter_readings enable row level security;
alter table meter_readings force row level security;

create policy account_isolation on meter_readings
    for all
    to relay_current_account
    using (account_id = current_setting('app.current_account', true))
    with check (account_id = current_setting('app.current_account', true));

grant select, insert, update, delete on meter_readings to relay_all_accounts, relay_current_account;
