CREATE TABLE users
(
    user_id serial PRIMARY KEY,
    name varchar(20) NOT null,
    email VARCHAR(25) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL
);

CREATE TABLE resources
(
    resource_id serial primary key,
    name varchar(100) not null,
    description TEXT,
    count int CHECK (count >= 0)
);

CREATE TABLE bookings
(
    booking_id serial primary key,
    resource_id int not null references resources(resource_id) on delete cascade,
    user_id int not null references users(user_id) on delete cascade,
    start_time TIMESTAMP not null,
    end_time TIMESTAMP not null,
    CONSTRAINT no_overlap UNIQUE (resource_id, start_time, end_time),
    CHECK (start_time < end_time)
);