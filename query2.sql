
-- name: UpdateNoteBody :execrows
update notes 
set body = ?
where id = ?;

-- name: UpdateNoteCategory :execrows
update notes
set category = ?
where id = ?;

-- name: UpdateNoteTitle :execrows
update notes
set title = ?
where id = ?;

-- name: DeleteCategoryNotes :execrows
delete from notes where category = ?;

-- name: DeleteNullCategoryNotes :execrows
delete from notes where category is null;

-- name: SelectNotes :many
select id, title, category from notes;

-- name: SelectNoteCategories :many
select category, count(id) as count from notes group by category;

-- name: SelectNotesWithCategory :many
select id, title from notes where category = ?;


-- name: DeleteNote :execrows
delete from notes where id = ?;


-- name: SelectNote :one
select * from notes where id = ?;

-- name: InsertNote :execrows
insert into notes (title, body, category) values (?, ?, ?);


