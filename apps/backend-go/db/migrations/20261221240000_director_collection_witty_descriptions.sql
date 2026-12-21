-- +goose Up
-- Refresh witty collection descriptions (no film lists). Safe if 21220000/21230000 already ran with old copy.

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

UPDATE collection SET description = 'Кадр настолько красивый, что забываешь спросить, кто выживет — и это не случайность.'
WHERE slug = 'director-ridley-scott';

UPDATE collection SET description = 'Нью-Йорк у него как родственник: громкий, любимый и то и дело не по закону.'
WHERE slug = 'director-martin-scorsese';

UPDATE collection SET description = 'Сначала смешно, потом неловко, потом проверяешь замок на двери.'
WHERE slug = 'director-bong-joon-ho';

UPDATE collection SET description = 'Шёпот в пустыне громче взрыва — и длится примерно столько же.'
WHERE slug = 'director-denis-villeneuve';

-- +goose Down
-- No reliable prior text; leave descriptions unchanged on down.
