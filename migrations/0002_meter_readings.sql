create table if not exists meter_readings (
    account_id text not null references accounts (id),
    meter_reading_id text not null,
    units integer not null check (units >= 1),
    occurred_at timestamptz not null,
    primary key (account_id, meter_reading_id)
);
