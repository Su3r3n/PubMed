import json
import clickhouse_connect
from pyspark.sql import SparkSession
from pyspark.sql.functions import from_json, col
from pyspark.sql.types import StructType, StructField, StringType, ArrayType

ARTICLE_SCHEMA = StructType([
    StructField('article_id', StringType(), False),
    StructField('title', StringType(), False),
    StructField('abstract', StringType(), True),
    StructField('authors', ArrayType(StringType()), True),
    StructField('pub_date', StringType(), True),
    StructField('source', StringType(), True),
    StructField('ingested_at', StringType(), True),
])

def get_clickhouse_client():
    """Подключение к ClickHouse HTTP интерфейсу"""
    return clickhouse_connect.get_client(
        host='localhost',
        port=8123,
        username='default',
        password='',
        database='biomed_analytics',
    )

def process_batch(batch_df, batch_id):
    """
    Обработчик микро-батча:
        1.Silver: Запись распарсенных данных в ClickHouse
    """
    count = batch_df.count()
    if count == 0:
        return

    print(f"\n[]Spark Batch {batch_id} Processing {count} articles")

    rows=batch_df.collect()
    data_to_insert=[]

    for r in rows:
        data_to_insert.append([
            r['article_id'],
            r['title'],
            r['abstract'] or '',
            r['authors'] or [],
            r['pub_date'] or '',
            r['source'] or '',
            r['ingested_at'] or '',
        ])
    ch_client = get_clickhouse_client()
    ch_client.insert(
        table='articles',
        data=data_to_insert,
        column_names=['article_id', 'title', 'abstract', 'authors', 'pub_date', 'source', 'ingested_at'],
    )
    print(f"Spark Batch {batch_id} Succesfully loaded {count} rows in ClickHouse")

def main():
    print("Initializing Apache Spark Session")

    spark= SparkSession.builder \
        .appName("BioMed-Pubmed-Stream-ETL") \
        .master("local[*]") \
        .config("spark.jars.packages","org.apache.spark:spark-sql-kafka-0-10_2.12:3.5.1") \
        .config("spark.sql.shuffle.partitions", "2") \
        .getOrCreate()
    spark.sparkContext.setLogLevel("WARN")
    print("Spark initialized. Connecting to Kafka topic 'raw-articles'...")
    # 2. Чтение потока из Kafka
    kafka_stream = spark.readStream \
        .format("kafka") \
        .option("kafka.bootstrap.servers", "localhost:9092") \
        .option("subscribe", "raw-articles") \
        .option("startingOffsets", "earliest") \
        .load()
    # 3. Парсинг JSON из поля 'value'
    parsed_stream = kafka_stream \
        .selectExpr("CAST(value AS STRING) as json_payload") \
        .select(from_json(col("json_payload"), ARTICLE_SCHEMA).alias("data")) \
        .select("data.*")
    # 4. Запуск Structured Streaming с микробатчами (foreachBatch)
    query = parsed_stream.writeStream \
        .foreachBatch(process_batch) \
        .start()
    print("Spark Structured Streaming is RUNNING. Waiting for new data...")
    query.awaitTermination()
if __name__ == "__main__":
    main()