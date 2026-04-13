# Start

update config.yaml

```
docker compose up -d
```

# Create short link with expire time

```
curl --location 'localhost:8098/create' \
--header 'Content-Type: application/json' \
--data '{
    "url": "http://google1.com",
    "expires_in": 10
}'

```

# create short link

```
curl --location 'localhost:8098/create' \
--header 'Content-Type: application/json' \
--data '{
    "url": "http://google.com"
}'
```


# Let's gooo
```
curl --location 'localhost:8098/GYgxg9  (localhost:8098/:short_code)'
```
