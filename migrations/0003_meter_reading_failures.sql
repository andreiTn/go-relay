create table meter_reading_failures (
    account_id text not null,
    meter_reading_id text not null,
    attempts integer not null,
    primary key (account_id, meter_reading_id)
);

alter table meter_reading_failures enable row level security;
alter table meter_reading_failures force row level security;

create policy account_isolation on meter_reading_failures
    for all
    to relay_current_account
    using (account_id = current_setting('app.current_account', true))
    with check (account_id = current_setting('app.current_account', true));

grant select, insert, update, delete on meter_reading_failures to relay_all_accounts, relay_current_account;
