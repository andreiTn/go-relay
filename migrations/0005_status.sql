create table if not exists status (
    id integer primary key,
    last_error text not null
);

insert into status (id, last_error) values (1, '')
on conflict (id) do nothing;
