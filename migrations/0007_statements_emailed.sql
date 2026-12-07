-- Remembers a successful send so a redelivered statement job does not mail twice.
alter table statements
    add column if not exists emailed boolean not null default false;
