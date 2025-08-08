create table notes(
    id integer not null check (id > 0),
    title text not null,
    body text not null,
    created_at text not null default CURRENT_TIMESTAMP,
    category text,

    primary key(id)
);





