#############
### BUILD ###
#############
FROM golang:1.27 AS build

# Everything will be executed in this working directory in the container
WORKDIR /app

# Copy all the Go source code
COPY workshop-service/. .

# Build a static binary: the run image has no C libraries
RUN CGO_ENABLED=0 go build -v -o bin/workshop

###########
### RUN ###
###########
# Only the binary and a few base files: no shell, no package manager, no Go toolchain
FROM gcr.io/distroless/static-debian13:nonroot AS run

# Copy from the "build" container the binary that we created in there
COPY --from=build /app/bin/workshop /app/bin/workshop

# No chgrp/chmod needed: the binary is world-executable, so OpenShift's random user can run it

# This a documentation line, it does not actually open up port 3000
EXPOSE 3000

# Command that is executed when running the container
CMD ["/app/bin/workshop"]
