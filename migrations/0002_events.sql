create table if not exists events (
    account_id text not null references accounts (id),
    event_id text not null,
    units integer not null check (units >= 1),
    occurred_at timestamptz not null,
    primary key (account_id, event_id)
);
