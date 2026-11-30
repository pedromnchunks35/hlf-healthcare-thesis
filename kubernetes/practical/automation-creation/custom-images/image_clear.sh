#!/bin/bash

# Define the image name
image_name=$1

# Get the image IDs for images with the specified name
image_ids=$(docker images --filter "reference=$image_name" -q)

# Loop through each image ID and remove the corresponding image
for id in $image_ids; do
    docker rmi "$id" --force
done
