#!/bin/bash

str="$*"

git add .
git commit -m "$str"
git push