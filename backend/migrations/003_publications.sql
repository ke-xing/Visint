CREATE TABLE visint_publications (
 content_key text PRIMARY KEY,
 body_html text NOT NULL,
 revision bigint NOT NULL DEFAULT 1,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE visint_publication_history (
 content_key text NOT NULL, revision bigint NOT NULL, body_html text NOT NULL,
 updated_at timestamptz NOT NULL, PRIMARY KEY(content_key,revision)
);
CREATE FUNCTION visint_archive_body() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO visint_publication_history VALUES(OLD.content_key,OLD.revision,OLD.body_html,OLD.updated_at);
 NEW.revision=OLD.revision+1; NEW.updated_at=now(); RETURN NEW;
END $$;
CREATE TRIGGER visint_archive_body BEFORE UPDATE ON visint_publications
 FOR EACH ROW EXECUTE FUNCTION visint_archive_body();
