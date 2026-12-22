BEGIN;
CREATE SEQUENCE mbox.memories_seq;
ALTER TABLE mbox.memories DROP CONSTRAINT memories_pkey;
ALTER TABLE mbox.memories ALTER COLUMN xid DROP NOT NULL;
ALTER TABLE mbox.memories ADD COLUMN id integer NOT NULL DEFAULT nextval('mbox.memories_seq');
ALTER TABLE mbox.memories ADD CONSTRAINT pk_memories_id PRIMARY KEY (id);
ALTER SEQUENCE mbox.memories_seq OWNED BY mbox.memories.id;
COMMIT;
