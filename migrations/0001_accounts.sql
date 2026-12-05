create table if not exists accounts (
    id text primary key
);

-- Businesses we invoice. A meter posts readings for one of these ids.
insert into accounts (id) values
    ('harbor-cafe'),
    ('ridge-clinic'),
    ('north-depot')
on conflict (id) do nothing;
