-- name: CountMemories :one
SELECT COUNT(*) FROM mbox.memories;

-- name: GetRandomMemory :one
-- The previous memory sorts last: it only comes back when it is the only one.
SELECT xid, author, content, append FROM mbox.memories ORDER BY xid = sqlc.arg(previous), RANDOM() LIMIT 1;

-- name: AddMemory :exec
INSERT INTO mbox.memories (xid, author, content, append) VALUES ($1, $2, $3, $4);
