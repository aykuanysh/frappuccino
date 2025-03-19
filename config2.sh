#!/bin/bash

git config --global user.email ""
git config --global user.name "Ayan"

echo "Git global configuration has been set successfully!"
echo "User Name:  $(git config --global user.name)"
echo "User Email: $(git config --global user.email)"