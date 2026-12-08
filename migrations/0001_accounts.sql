-- relay_all_accounts: BYPASSRLS for stats and id lookups.
-- relay_current_account: RLS role; set app.current_account per transaction.
-- Set LOGIN passwords after migrate (see README / commands.md).

create role relay_all_accounts login bypassrls;
create role relay_current_account login nosuperuser nocreatedb nocreaterole;

grant usage on schema public to relay_all_accounts, relay_current_account;

create table accounts (
    id text primary key
);

-- Businesses we invoice. A meter posts readings for one of these ids.
insert into accounts (id) values
    ('harbor-cafe'),
    ('ridge-clinic'),
    ('north-depot');

grant select, insert, update, delete on accounts to relay_all_accounts;
-- SELECT on accounts is required for FK checks when inserting readings/statements.
grant select on accounts to relay_current_account;
