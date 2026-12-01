UPDATE reminder_quicksets SET settings=jsonb_set(settings,'{id}',to_jsonb(id::text))
WHERE settings->>'id' IS DISTINCT FROM id::text;
