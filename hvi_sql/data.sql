INSERT INTO role (indice, name) VALUES (0, 'new');
INSERT INTO role (indice, name) VALUES (1, 'advanced');
INSERT INTO role (indice, name) VALUES (2, 'moderator');
INSERT INTO role (indice, name) VALUES (3, 'administrator');

INSERT INTO account (
	id,
	username,
	email,
	hashed_password,
	is_email_verified,
	date_account_creation,
	date_last_connection,
	role
) VALUES (
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'admin',
	'admin@hvi.fr',
	'\x2500c6c1a7c0dcb016de90b22c6176f025bfbaa6801ef4ce0510bb56a9a76dfd2260c175e5bc668c7019a6a240fbbb2168b3afd73983990a5d3bda45a527680e',
	true,
	'2026-10-09 13:50:38 CET',
	'2026-10-09 13:50:38 CET',
	3
);

INSERT INTO account (
	id,
	username,
	email,
	hashed_password,
	is_email_verified,
	date_account_creation,
	date_last_connection,
	role
) VALUES (
	'8886c8b2-1459-45a6-94fb-7ad4ad5d7d42',
	'modo',
	'modo@hvi.fr',
	'\x3e7e7b7e7efc6a21d159b357cb1cf0adfd41500a4a4457cb9eb3e33c41e0fa6f46a9635b47e996d579d1f6f6ad572eebe765d1aca3c2326160a2990158ccdafe',
	false,
	'2026-10-09 13:50:38 CET',
	'2026-10-09 13:50:38 CET',
	2
);

INSERT INTO category (
	id,
	name,
	date_creation,
	date_last_modification,
	id_creator,
	id_last_editor
) VALUES (
	'5a4761ae-d3e7-47a6-b00d-3f7285f441d6',
	'Témoignages de Victimes et de Proches',
	'2026-10-09 13:54:21 CET',
	'2026-10-09 13:54:21 CET',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec'
);

INSERT INTO section (
	id,
	name,
	is_visible_by_external,
	id_category,
	date_creation,
	date_last_modification,
	id_creator,
	id_last_editor
) VALUES (
	'09da059e-6e49-4ef2-a88a-def90715a791',
	'Témoignages de victimes visibles par tous',
	true,
	'5a4761ae-d3e7-47a6-b00d-3f7285f441d6',
	'2026-10-09 13:56:54 CET',
	'2026-10-09 13:56:54 CET',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec'
);

INSERT INTO section (
	id,
	name,
	is_visible_by_external,
	id_category,
	date_creation,
	date_last_modification,
	id_creator,
	id_last_editor
) VALUES (
	'497dcba3-ecbf-4587-a2dd-5eb0665e6880',
	'Témoignages de victimes visibles par les membres uniquement',
	false,
	'5a4761ae-d3e7-47a6-b00d-3f7285f441d6',
	'2026-10-11 09:01:05 CET',
	'2026-10-11 09:01:05 CET',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec'
);

INSERT INTO subject (
	id,
	title,
	is_pinned,
	id_section,
	date_creation,
	date_last_modification,
	id_creator,
	id_last_editor
) VALUES (
	'02a784ce-8a99-4b4f-b151-bec3b4830f2b',
	'Abus à 9 ans',
	false,
	'09da059e-6e49-4ef2-a88a-def90715a791',
	'2026-10-11 10:11:19 CET',
	'2026-10-11 10:11:19 CET',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec'
);

INSERT INTO message (
	id,
	content,
	id_subject,
	is_first_message,
	date_creation,
	date_last_modification,
	id_creator,
	id_last_editor
) VALUES (
	'93605524-b798-4a57-8f82-218650b1c18a',
	'J''ai été abusé à 9 ans par l''amie d''une de mes amies à un anniversaire.',
	'02a784ce-8a99-4b4f-b151-bec3b4830f2b',
	true,
	'2026-10-11 10:11:19 CET',
	'2026-10-11 10:11:19 CET',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec',
	'f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec'
);
