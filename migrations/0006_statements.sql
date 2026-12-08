create table statements (
    id text primary key,
    account_id text not null references accounts (id),
    window_start timestamptz not null,
    window_end timestamptz not null,
    status text not null,
    units integer,
    total_cents integer,
    -- Remembers a successful send so a redelivered statement job does not mail twice.
    emailed boolean not null default false
);

alter table statements enable row level security;
alter table statements force row level security;

create policy account_isolation on statements
    for all
    to relay_current_account
    using (account_id = current_setting('app.current_account', true))
    with check (account_id = current_setting('app.current_account', true));

grant select, insert, update, delete on statements to relay_all_accounts, relay_current_account;
