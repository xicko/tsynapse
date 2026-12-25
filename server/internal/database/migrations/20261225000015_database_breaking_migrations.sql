-- +goose Up
CREATE TABLE breaking_migrations (
    version bigint PRIMARY KEY
);
