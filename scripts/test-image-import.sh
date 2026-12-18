#!/bin/sh
set -eu

image=${1:?pass the API image to test}
mongo=$(docker run --rm -d mongo:8.0)
trap 'docker stop "$mongo" >/dev/null' EXIT

for attempt in 1 2; do
    docker run --rm --network "container:$mongo" \
        -e MONGODB_URI=mongodb://127.0.0.1:27017 \
        -e MONGODB_DATABASE=image_test "$image" ./import-srd

    docker exec "$mongo" mongosh image_test --quiet --eval '
        for (const edition of ["5e", "5.5e"]) {
            for (const [language, name] of [["it", "Barbaro"], ["en", "Barbarian"]]) {
                const key = {edition, language, slug: "barbarian"}
                if (db.classes.countDocuments(key) !== 1 || db.classes.findOne(key).data.name !== name) {
                    throw new Error(JSON.stringify(key))
                }
            }
        }
        print("Verified both editions in Italian and English")'
done
