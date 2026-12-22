-- name: CountMemories :one
SELECT COUNT(*) FROM mbox.memories;

-- name: GetRandomMemory :one
SELECT author, content, append FROM mbox.memories ORDER BY RANDOM() LIMIT 1;

-- name: AddMemory :exec
INSERT INTO mbox.memories (xid, author, content, append) VALUES ($1, $2, $3, $4);
