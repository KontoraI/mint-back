set -e

SERVICE=$1
ACTION=$2
ARG=$3

case "$SERVICE" in
    user)
        PORT=5433
        ;;
    auth)
        PORT=5432
        ;;
    *)
        exit 1
        ;;
esac

case "$ACTION" in
    force)
        migrate -path ./schema/migrations/$SERVICE \
                -database "postgresql://${SERVICE}_service:yUo%3Buok%40J%7Cx1H%3A@localhost:$PORT/${SERVICE}_service?sslmode="disable"" \
                $ACTION $ARG
    ;;
    *)
        migrate -path ./schema/migrations/$SERVICE \
                -database "postgresql://${SERVICE}_service:yUo%3Buok%40J%7Cx1H%3A@localhost:$PORT/${SERVICE}_service?sslmode="disable"" \
                $ACTION
    ;;
esac
