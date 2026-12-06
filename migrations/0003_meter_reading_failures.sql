create table if not exists meter_reading_failures (
    account_id text not null,
    meter_reading_id text not null,
    attempts integer not null,
    primary key (account_id, meter_reading_id)
);
