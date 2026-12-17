ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_pending_encrypted BYTEA;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS csrf_token_hash BYTEA;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS ip_address TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_agent TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS site_settings (
  singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
  site_title TEXT NOT NULL DEFAULT '旁枝 · Side Notes',
  site_description TEXT NOT NULL DEFAULT '',
  author_name TEXT NOT NULL DEFAULT 'Nan Li',
  author_bio TEXT NOT NULL DEFAULT '',
  author_location TEXT NOT NULL DEFAULT '',
  github_url TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO site_settings (singleton, site_description, author_bio, author_location, github_url)
VALUES (true, '关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。', '后端工程师，关注推荐系统架构与大、小模型协同。', '上海', 'https://github.com/spln13')
ON CONFLICT (singleton) DO NOTHING;

CREATE INDEX IF NOT EXISTS posts_scheduled_idx ON posts (scheduled_at) WHERE status = 'scheduled';
