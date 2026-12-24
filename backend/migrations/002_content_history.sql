-- Row history lives in the same transaction as the edit. Never capture credentials,
-- uploads, request headers or session cookies. Restrict access to this table.
CREATE TABLE visint_content_history (
 revision_id bigserial PRIMARY KEY, recorded_at timestamptz NOT NULL DEFAULT now(),
 entity text NOT NULL, record_id bigint NOT NULL, operation text NOT NULL,
 database_actor name NOT NULL, previous jsonb, current_value jsonb
);
CREATE INDEX visint_history_record ON visint_content_history(entity,record_id,revision_id DESC);
CREATE FUNCTION visint_record_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'UPDATE' AND TG_TABLE_NAME = 'news'
    AND (to_jsonb(OLD) - 'views' - 'updated_at') = (to_jsonb(NEW) - 'views' - 'updated_at') THEN
   RETURN NULL;
 END IF;
 INSERT INTO visint_content_history(entity,record_id,operation,database_actor,previous,current_value)
 VALUES (TG_TABLE_NAME,COALESCE(NEW.id,OLD.id),TG_OP,current_user,to_jsonb(OLD),to_jsonb(NEW));
 RETURN NULL;
END $$;
DO $$
DECLARE tbl text;
BEGIN
 FOREACH tbl IN ARRAY ARRAY['teachers','students','awards','news','graduas','compositions','teach_awards','projects'] LOOP
  EXECUTE format('CREATE TRIGGER visint_history AFTER INSERT OR UPDATE OR DELETE ON %I FOR EACH ROW EXECUTE FUNCTION visint_record_edit()',tbl);
 END LOOP;
END $$;
