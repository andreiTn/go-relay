create table if not exists accounts (
    id text primary key
);

insert into accounts (id) values
    ('alpha'),
    ('bravo'),
    ('charlie')
on conflict (id) do nothing;
