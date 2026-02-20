create table if not exists users (
    id serial primary key,
    name varchar(255) not null,
    email varchar(255) not null unique,
    age int not null check (age >= 0),
    city varchar(100) not null
);

insert into users (name, email, age, city)
values ('John Doe', 'john.doe@example.com', 30, 'Almaty')
on conflict (email) do nothing;
