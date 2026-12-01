.PHONY: dev install test build start

dev: install
	npm run dev

install:
	npm ci

test:
	npm test

build:
	npm run build

start:
	npm start
