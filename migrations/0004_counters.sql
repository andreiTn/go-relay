create table counters (
    name text primary key,
    value integer not null
);

insert into counters (name, value) values
    ('duplicates', 0),
    ('worker_in_flight', 0);

grant select, insert, update, delete on counters to relay_all_accounts;
