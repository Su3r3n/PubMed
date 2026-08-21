import json
import urllib.request
from pyspark.sql import SparkSession
from pyspark.sql.functions import from_json, col
from pyspark.sql.types import StructType, StructField, StringType, ArrayType

# 1. Схема статьи
ARTICLE_SCHEMA = StructType([
    StructField("article_id", StringType(), False),
    StructField("title", StringType(), False),
    StructField("abstract", StringType(), True),
    StructField("authors", ArrayType(StringType()), True),
    StructField("pub_date", StringType(), True),
    StructField("source", StringType(), True),
    StructField("ingested_at", StringType(), True)
])


def insert_to_clickhouse(rows):
    """Отправка пачки JSON-строк напрямую в ClickHouse HTTP API"""
    url = "http://clickhouse:8123/?query=INSERT%20INTO%20biomed_analytics.articles%20FORMAT%20JSONEachRow"

    payload = []
    for r in rows:
        payload.append(json.dumps({
            "article_id": r['article_id'],
            "title": r['title'],
            "abstract": r['abstract'] or "",
            "authors": r['authors'] or [],
            "pub_date": r['pub_date'] or "",
            "source": r['source'] or "",
            "ingested_at": r['ingested_at'] or ""
        }))

    data = "\n".join(payload).encode('utf-8')
    req = urllib.request.Request(url, data=data, method='POST')

    with urllib.request.urlopen(req) as resp:
        if resp.status != 200:
            raise RuntimeError(f"ClickHouse HTTP error: {resp.status}")


def process_batch(batch_df, batch_id):
    count = batch_df.count()
    if count == 0:
        return

    print(f"\n[Spark Batch {batch_id}] Processing {count} articles...", flush=True)

    rows = batch_df.collect()
    insert_to_clickhouse(rows)

    print(f"[Spark Batch {batch_id}] Successfully loaded {count} rows into ClickHouse!", flush=True)


def main():
    print("Initializing Apache Spark in Docker...", flush=True)

    spark = SparkSession.builder \
        .appName("BioMed-PubMed-Stream-ETL") \
        .master("local[*]") \
        .config("spark.sql.shuffle.partitions", "2") \
        .getOrCreate()

    spark.sparkContext.setLogLevel("WARN")
    print("Spark initialized. Connecting to Kafka topic 'raw-articles'...", flush=True)

    kafka_stream = spark.readStream \
        .format("kafka") \
        .option("kafka.bootstrap.servers", "kafka:29092") \
        .option("subscribe", "raw-articles") \
        .option("startingOffsets", "earliest") \
        .load()

    parsed_stream = kafka_stream \
        .selectExpr("CAST(value AS STRING) as json_payload") \
        .select(from_json(col("json_payload"), ARTICLE_SCHEMA).alias("data")) \
        .select("data.*")

    query = parsed_stream.writeStream \
        .foreachBatch(process_batch) \
        .start()

    print("Spark Structured Streaming is RUNNING. Waiting for new data...", flush=True)
    query.awaitTermination()


if __name__ == "__main__":
    main()