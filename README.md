# Gator
This is an RSS feed aggregator CLI tool. 

## Prerequisites

In order to be able to run this project successfully, you will need the
following.

Have go installed, you can install it from here: [https://go.dev/doc/install](https://go.dev/doc/install)

A postgres instance. I have provided a docker compose file, which would obviosly
require that docker is installed on the system. However, you may run a postgres
instance any other way.

You will need to install goose to be able run database migrations, install as
follows:

```
go install github.com/pressly/goose/v3/cmd/goose@latest
```

### Running with docker compose
Create a copy of the .env.example file and save it as .env, update the password
to whatever you like. 
Then you should be able to get a local instance of postgres running. 

You should then be able to get a shell into the instance using

```
docker exec -it postgres psql
```

You can even install the standlone psql binary directly on your setup.
```
psql "postgres://postgres:<password>@127.0.0.1:5432/gator"
```

### Postgres migrations
Once postgres is installed you will need to run the migrations.
Navigate to `sql/schemas` and run the migrations as follows:

```
goose postgres "postgres://postgres:<password>@127.0.0.1:5432/gator" up
```


### Build and install gator
Use the following commands to build and install the gator binary, ensure that
you are in the project root
```
go install
```

## Create the configuration file
Create the file `~/.gatorconfig.json`. It only requires the following content.

```
{
  "db_url": "postgres://postgres:<password>@127.0.0.1:5432/gator?sslmode=disable",
}
```

## Available commands
You are then ready, the following commands are available

- "login" - Used to login (only relevant if multiple users)
- "register" - Run this to create a user for yourself (this will also log you in)
- "reset" - This is rarely used, but it will basically wipe the DB
- "users" - This lists all users on the instance
- "agg" - This is the agg command, this aggregates added feeds at a given
interval, run this in another terminal while you use the application (you run
this periodically as well)
- "addfeed" - This is used to add new feeds to be aggregated
- "feeds" - This will list all feeds that exist on the system
- "follow" - This can be used to follow feeds added by other users
- "following" - This lists feeds followed by the current user
- "unfollow" - Unfollow a followed feed
- "browse" - This will print the most recent posts, it also takes a second
parameter for number of posts to return
