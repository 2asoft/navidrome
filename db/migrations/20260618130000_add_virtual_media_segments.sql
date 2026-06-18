-- +goose Up
alter table media_file add column media_kind varchar default 'physical' not null;
create index if not exists media_file_media_kind on media_file(media_kind);

create table if not exists media_segment (
    media_file_id varchar not null
        primary key
        references media_file(id)
            on delete cascade,
    library_id integer not null
        references library(id)
            on delete cascade,
    source_path varchar default '' not null,
    source_media_file_id varchar default '' not null,
    start_ns integer default 0 not null,
    end_ns integer default 0 not null,
    start_frame75 integer,
    end_frame75 integer,
    provider_name varchar default '' not null,
    provider_key varchar default '' not null,
    provider_version varchar default '' not null,
    provider_data jsonb default '{}' not null,
    created_at datetime default (datetime(current_timestamp, 'localtime')) not null,
    updated_at datetime default (datetime(current_timestamp, 'localtime')) not null,
    unique(library_id, provider_name, provider_key)
);

create index if not exists media_segment_library_provider_key on media_segment(library_id, provider_name, provider_key);
create index if not exists media_segment_library_source_path on media_segment(library_id, source_path);
create index if not exists media_segment_source_media_file_id on media_segment(source_media_file_id);

create table if not exists media_segment_dependency (
    provider_name varchar default '' not null,
    provider_key varchar default '' not null,
    library_id integer not null
        references library(id)
            on delete cascade,
    path varchar default '' not null,
    kind varchar default '' not null,
    size integer default 0 not null,
    mod_time datetime default '0000-00-00 00:00:00' not null,
    content_hash varchar default '' not null,
    primary key(provider_name, provider_key, library_id, path)
);

create index if not exists media_segment_dependency_library_path on media_segment_dependency(library_id, path);

-- +goose Down
drop index if exists media_segment_dependency_library_path;
drop table if exists media_segment_dependency;
drop index if exists media_segment_source_media_file_id;
drop index if exists media_segment_library_source_path;
drop index if exists media_segment_library_provider_key;
drop table if exists media_segment;
drop index if exists media_file_media_kind;
alter table media_file drop column media_kind;
