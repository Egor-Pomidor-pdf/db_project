FROM node:22-alpine AS builder
WORKDIR /src
COPY package.json yarn.lock ./
RUN yarn install --frozen-lockfile
COPY src/ src/
COPY index.html vite.config.js ./
RUN yarn build

FROM nginx:1.28-alpine
COPY --from=builder /src/dist/ /usr/share/nginx/html/
