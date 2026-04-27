CREATE TABLE "user"(
    "id" UUID NOT NULL,
    "username" VARCHAR(255) NOT NULL,
    "phone" VARCHAR(255) NOT NULL,
    "email" VARCHAR(255) NULL,
    "activated" BOOLEAN NOT NULL,
    "avatar_url" TEXT NULL,
    "role" VARCHAR(255) CHECK
        ("role" IN('normal', 'tipster')) NOT NULL DEFAULT 'normal',
        "last_login_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL,
        "created_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL,
        "updated_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "user" ADD PRIMARY KEY("id");
CREATE TABLE "tipster"(
    "user_id" UUID NOT NULL,
    "verified" BOOLEAN NOT NULL,
    "bio" TEXT NOT NULL,
    "category" VARCHAR(255)[] NOT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL,
        "updated_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "tipster" ADD PRIMARY KEY("user_id");
COMMENT
ON COLUMN
    "tipster"."category" IS 'list of sports the tipster focuses on';
CREATE TABLE "follow"(
    "id" UUID NOT NULL,
    "follower_id" UUID NOT NULL,
    "tipster_id" UUID NOT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "follow" ADD PRIMARY KEY("id");
CREATE TABLE "betslip"(
    "id" UUID NOT NULL,
    "tipster_id" UUID NOT NULL,
    "odds" DECIMAL(8, 2) NOT NULL,
    "stake_price" DECIMAL(8, 2) NOT NULL,
    "risk_level" VARCHAR(255) CHECK
        (
            "risk_level" IN('low', 'medium', 'high')
        ) NOT NULL DEFAULT 'low',
        "expires_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL,
        "status" VARCHAR(255)
    CHECK
        (
            "status" IN(
                'pending',
                'approaved',
                'active',
                'expired'
            )
        ) NOT NULL DEFAULT 'pending',
        "sport" VARCHAR(255)
    CHECK
        (
            "sport" IN('football', 'basketball')
        ) NOT NULL DEFAULT 'football',
        "created_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL,
        "updated_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "betslip" ADD PRIMARY KEY("id");
CREATE TABLE "tipster_post"(
    "id" UUID NOT NULL,
    "tipster_id" UUID NOT NULL,
    "content" TEXT NOT NULL,
    "image_url" VARCHAR(255) NOT NULL,
    "post_type" VARCHAR(255) CHECK
        ("post_type" IN('tip', '')) NOT NULL,
        "status" VARCHAR(255)
    CHECK
        ("status" IN('draft', 'published')) NOT NULL,
        "created_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "tipster_post" ADD PRIMARY KEY("id");
CREATE TABLE "bookmaker"(
    "id" UUID NOT NULL,
    "betslip_id" UUID NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "code" VARCHAR(255) NOT NULL,
    "promo_code" VARCHAR(255) NULL,
    "slip_attachment_url" TEXT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL,
        "updated_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "bookmaker" ADD PRIMARY KEY("id");
CREATE TABLE "comment"(
    "id" UUID NOT NULL,
    "post_id" UUID NOT NULL,
    "parent_id" UUID NOT NULL,
    "content" TEXT NOT NULL,
    "user_id" UUID NOT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "comment" ADD PRIMARY KEY("id");
COMMENT
ON COLUMN
    "comment"."parent_id" IS 'This is a reply to a comment, so if it is null, it means it''s a direct comment to the post not a reply';
CREATE TABLE "like"(
    "id" UUID NOT NULL,
    "post_id" UUID NULL,
    "comment_id" UUID NULL,
    "user_id" UUID NOT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "like" ADD PRIMARY KEY("id");
CREATE TABLE "purhcase"(
    "id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "betslip_id" UUID NOT NULL,
    "transaction_id" UUID NOT NULL,
    "amount" DECIMAL(8, 2) NOT NULL,
    "created_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "purhcase" ADD PRIMARY KEY("id");
CREATE TABLE "otp_verification"(
    "id" UUID NOT NULL,
    "phone" VARCHAR(255) NOT NULL,
    "otp_hash" TEXT NOT NULL,
    "attempts" SMALLINT NOT NULL,
    "expires_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL,
        "created_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "otp_verification" ADD PRIMARY KEY("id");
CREATE TABLE "session"(
    "id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "token" TEXT NOT NULL,
    "device_info" VARCHAR(255) NOT NULL,
    "ip_address" VARCHAR(255) NOT NULL,
    "revoked" BOOLEAN NOT NULL,
    "last_active_at" TIMESTAMP(0) WITH
        TIME zone NOT NULL,
        "expires_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL,
        "created_at" TIMESTAMP(0)
    WITH
        TIME zone NOT NULL
);
ALTER TABLE
    "session" ADD PRIMARY KEY("id");
CREATE TABLE "other_tables"(
    "notification" VARCHAR(255) NOT NULL,
    "payment_request" VARCHAR(255) NOT NULL,
    "transaction" VARCHAR(255) NOT NULL,
    "admin_activity" VARCHAR(255) NOT NULL,
    "tipster_performance" VARCHAR(255) NOT NULL,
    "promotion" VARCHAR(255) NOT NULL,
    "banner" VARCHAR(255) NOT NULL
);
ALTER TABLE
    "other_tables" ADD PRIMARY KEY("notification");
ALTER TABLE
    "session" ADD CONSTRAINT "session_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "user"("id");
ALTER TABLE
    "like" ADD CONSTRAINT "like_post_id_foreign" FOREIGN KEY("post_id") REFERENCES "tipster_post"("id");
ALTER TABLE
    "like" ADD CONSTRAINT "like_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "user"("id");
ALTER TABLE
    "comment" ADD CONSTRAINT "comment_parent_id_foreign" FOREIGN KEY("parent_id") REFERENCES "comment"("id");
ALTER TABLE
    "betslip" ADD CONSTRAINT "betslip_tipster_id_foreign" FOREIGN KEY("tipster_id") REFERENCES "tipster"("user_id");
ALTER TABLE
    "bookmaker" ADD CONSTRAINT "bookmaker_betslip_id_foreign" FOREIGN KEY("betslip_id") REFERENCES "betslip"("id");
ALTER TABLE
    "purhcase" ADD CONSTRAINT "purhcase_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "user"("id");
ALTER TABLE
    "like" ADD CONSTRAINT "like_comment_id_foreign" FOREIGN KEY("comment_id") REFERENCES "comment"("id");
ALTER TABLE
    "comment" ADD CONSTRAINT "comment_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "user"("id");
ALTER TABLE
    "follow" ADD CONSTRAINT "follow_follower_id_foreign" FOREIGN KEY("follower_id") REFERENCES "user"("id");
ALTER TABLE
    "tipster_post" ADD CONSTRAINT "tipster_post_tipster_id_foreign" FOREIGN KEY("tipster_id") REFERENCES "tipster"("user_id");
ALTER TABLE
    "purhcase" ADD CONSTRAINT "purhcase_betslip_id_foreign" FOREIGN KEY("betslip_id") REFERENCES "betslip"("id");
ALTER TABLE
    "follow" ADD CONSTRAINT "follow_tipster_id_foreign" FOREIGN KEY("tipster_id") REFERENCES "tipster"("user_id");
ALTER TABLE
    "comment" ADD CONSTRAINT "comment_post_id_foreign" FOREIGN KEY("post_id") REFERENCES "tipster_post"("id");
ALTER TABLE
    "tipster" ADD CONSTRAINT "tipster_user_id_foreign" FOREIGN KEY("user_id") REFERENCES "user"("id");