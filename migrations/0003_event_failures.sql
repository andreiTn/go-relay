create table if not exists event_failures (
    account_id text not null,
    event_id text not null,
    attempts integer not null,
    primary key (account_id, event_id)
);
