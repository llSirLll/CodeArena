CREATE TABLE IF NOT EXISTS users (
 id serial PRIMARY KEY,
 username varchar(32) UNIQUE NOT NULL,
 password_hash text NOT NULL,
 role text NOT NULL DEFAULT 'user' CHECK(role IN ('user','admin')),
 blocked boolean NOT NULL DEFAULT false,
 rating integer NOT NULL DEFAULT 1000
);

CREATE TABLE IF NOT EXISTS sessions (
 token text PRIMARY KEY,
 user_id integer NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
 id serial PRIMARY KEY,
 name varchar(60) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS tasks (
 id serial PRIMARY KEY,
 category_id integer NOT NULL REFERENCES categories(id),
 title varchar(100) NOT NULL,
 question text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('test','short','code')),
 options text NOT NULL DEFAULT '',
 answer varchar(200) NOT NULL,
 level integer NOT NULL CHECK(level BETWEEN 1 AND 3)
);

-- Название сохраняется даже после удаления задания.
CREATE TABLE IF NOT EXISTS submissions (
 id serial PRIMARY KEY,
 user_id integer NOT NULL REFERENCES users(id),
 task_id integer REFERENCES tasks(id) ON DELETE SET NULL,
 title text NOT NULL,
 response varchar(200) NOT NULL,
 correct boolean NOT NULL,
 points integer NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS one_solution ON submissions(user_id,task_id) WHERE correct;
CREATE INDEX IF NOT EXISTS user_history ON submissions(user_id,id DESC);
