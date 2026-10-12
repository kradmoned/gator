-- +goose Up
Create TABLE users(
  id UUID PRIMARy KEY,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  name TEXT UNIQUE NOT NULL
);



-- +goose Down 
Drop TABLE users;
