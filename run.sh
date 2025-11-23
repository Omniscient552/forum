#!/bin/bash
     find . -name ".DS_Store" -delete
     docker build -t forum-image .
     docker stop forum-container || true
     docker rm forum-container || true
     docker run -p 8080:8080 --detach --name forum-container forum-image
     docker logs forum-container