-- +goose Up
UPDATE collection SET description = 'Четыре свидетеля — четыре правды. Пятый уже ушёл переосмысливать жизнь.'
WHERE slug = 'director-akira-kurosawa';

UPDATE collection SET description = 'Считает, что сцена без диалога — это монтажная ошибка.'
WHERE slug = 'director-quentin-tarantino';

UPDATE collection SET description = 'Собрал сюжет как часы и не приложил инструкцию, как их читать.'
WHERE slug = 'director-christopher-nolan';

UPDATE collection SET description = 'Сначала красиво и вежливо — потом очень некрасиво и по делу.'
WHERE slug = 'director-park-chan-wook';

UPDATE collection SET description = 'Уже знает, кто виноват. Ты догадаешься, когда закроются титры.'
WHERE slug = 'director-david-fincher';

-- +goose Down
UPDATE collection SET description = 'Фильмография режиссёра — оценивай и закрывай.'
WHERE slug IN (
  'director-akira-kurosawa',
  'director-quentin-tarantino',
  'director-christopher-nolan',
  'director-park-chan-wook',
  'director-david-fincher'
);
