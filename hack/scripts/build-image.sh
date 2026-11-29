#!/usr/bin/env sh

set -e

if [ -z ${IMAGE_VERSION} ]; then
    echo "IMAGE_VERSION env var needs to be set"
    exit 1
fi

REPOSITORY="star0x4b/"
IMAGE="grafterm"


docker build \
    --build-arg VERSION=${IMAGE_VERSION} \
    -t ${REPOSITORY}${IMAGE}:${IMAGE_VERSION} \
    -f ./docker/prod/Dockerfile .