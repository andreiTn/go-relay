create table status (
    id integer primary key,
    last_error text not null
);

insert into status (id, last_error) values (1, '');

grant select, insert, update, delete on status to relay_all_accounts;
