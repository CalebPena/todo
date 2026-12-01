ALTER TABLE users ADD COLUMN default_quickset_id UUID REFERENCES reminder_quicksets(id) ON DELETE SET NULL;

CREATE FUNCTION create_default_quickset() RETURNS TRIGGER AS $$
DECLARE
    quickset_id UUID := md5('todo-default-reminder-' || NEW.id::text)::uuid;
BEGIN
    INSERT INTO reminder_quicksets(id,user_id,settings) VALUES(quickset_id,NEW.id,
        jsonb_build_object('id',quickset_id::text,'name','Default',
            'year',jsonb_build_object('mode','keep','value',0),
            'month',jsonb_build_object('mode','keep','value',0),
            'day',jsonb_build_object('mode','keep','value',0),
            'hour',jsonb_build_object('mode','offset','value',1),
            'minute',jsonb_build_object('mode','keep','value',0),
            'repeat','none','interval',1,'unit','days','weekdays','[]'::jsonb));
    UPDATE users SET default_quickset_id=quickset_id WHERE id=NEW.id;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

INSERT INTO reminder_quicksets(id,user_id,settings)
SELECT md5('todo-default-reminder-' || u.id::text)::uuid,u.id,
    COALESCE(u.default_reminder,jsonb_build_object(
        'year',jsonb_build_object('mode','keep','value',0),
        'month',jsonb_build_object('mode','keep','value',0),
        'day',jsonb_build_object('mode','keep','value',0),
        'hour',jsonb_build_object('mode','offset','value',1),
        'minute',jsonb_build_object('mode','keep','value',0),
        'repeat','none','interval',1,'unit','days','weekdays','[]'::jsonb))
    || jsonb_build_object('id',(md5('todo-default-reminder-' || u.id::text)::uuid)::text,'name','Default')
FROM users u;

UPDATE users SET default_quickset_id=md5('todo-default-reminder-' || id::text)::uuid;
ALTER TABLE users DROP COLUMN default_reminder;
CREATE TRIGGER users_create_default_quickset AFTER INSERT ON users
FOR EACH ROW EXECUTE FUNCTION create_default_quickset();
