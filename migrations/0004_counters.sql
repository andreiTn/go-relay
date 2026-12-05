create table if not exists counters (
    name text primary key,
    value integer not null
);

insert into counters (name, value) values ('duplicates', 0)
on conflict (name) do nothing;

insert into counters (name, value) values ('worker_in_flight', 0)
on conflict (name) do nothing;