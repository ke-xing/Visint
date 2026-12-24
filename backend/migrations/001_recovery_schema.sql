-- Preserve the recovered GORM table/column names and soft-delete semantics.
-- Existing tables are not dropped or rewritten. Verify the old schema in staging first.
CREATE TABLE IF NOT EXISTS teachers (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name varchar(100), img_url varchar(255), link_url varchar(255), md_url varchar(255), profile varchar(255), rank integer);
CREATE TABLE IF NOT EXISTS students (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name varchar(100), img_url varchar(255), category varchar(100), md_url varchar(255), profile varchar(255), grade integer);
CREATE TABLE IF NOT EXISTS awards (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name varchar(100), img_url varchar(255), link_url varchar(255), md_url varchar(255), profile varchar(255), rank integer);
CREATE TABLE IF NOT EXISTS news (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 title varchar(255), md_url varchar(255), img_folder varchar(255), abstract varchar(255), time timestamp, views bigint);
CREATE TABLE IF NOT EXISTS graduas (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 grade varchar(100), name varchar(100), major varchar(100), work varchar(100), category varchar(100));
CREATE TABLE IF NOT EXISTS compositions (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name varchar(100), time varchar(100), award varchar(100), teacher varchar(100));
CREATE TABLE IF NOT EXISTS teach_awards (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 time varchar(255), grade varchar(255), level varchar(255), name varchar(255), man varchar(100), rank integer);
CREATE TABLE IF NOT EXISTS projects (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name varchar(255), source varchar(100), time varchar(255));
