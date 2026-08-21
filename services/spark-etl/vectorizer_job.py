import time
import torch
import psycopg2
from psycopg2.extras import execute_values
import clickhouse_connect
from sentence_transformers import SentenceTransformer
from tqdm import tqdm

# 1. Проверяем видеокарту
device = "cuda" if torch.cuda.is_available() else "cpu"
print(f"==================================================")
if device == "cuda":
    print(f"🚀 ЗАПУСК НА ВИДЕОКАРТЕ: {torch.cuda.get_device_name(0)}")
    print(f"Память GPU: {torch.cuda.get_device_properties(0).total_memory / 1e9:.2f} GB")
else:
    print("⚠️ Видеокарта не определена, используется процессор.")
print(f"==================================================\n")

print("Загрузка модели 'all-MiniLM-L6-v2' в видеопамять...")
model = SentenceTransformer('sentence-transformers/all-MiniLM-L6-v2', device=device)

def get_clickhouse():
    return clickhouse_connect.get_client(host='localhost', port=8123, username='default', database='biomed_analytics')

def get_postgres():
    return psycopg2.connect(
        host="localhost",
        port=5432,
        dbname="biomed_db",
        user="postgres",
        password="postgrespassword"
    )

def chunk_text(text, max_chars=800, overlap=100):
    if len(text) <= max_chars:
        return [text]
    chunks = []
    start = 0
    while start < len(text):
        end = start + max_chars
        chunks.append(text[start:end])
        start += max_chars - overlap
    return chunks

def main():
    ch_client = get_clickhouse()
    pg_conn = get_postgres()
    pg_cur = pg_conn.cursor()

    print("1. Чтение статей из ClickHouse...")
    result = ch_client.query("SELECT article_id, title, abstract FROM biomed_analytics.articles WHERE abstract != ''")
    rows = result.result_rows
    print(f"Загружено {len(rows)} статей.")

    print("2. Нарезка на чанки...")
    all_chunks_data = []
    texts_to_embed = []

    for article_id, title, abstract in rows:
        full_text = f"Title: {title}\nAbstract: {abstract}"
        chunks = chunk_text(full_text)
        for idx, chunk in enumerate(chunks):
            all_chunks_data.append((article_id, idx, chunk))
            texts_to_embed.append(chunk)

    total_chunks = len(texts_to_embed)
    print(f"Всего подготовлено {total_chunks} чанков.")
    print("3. Запуск GPU-векторизации...\n")

    insert_query = """
    INSERT INTO article_embeddings (article_id, chunk_index, chunk_text, embedding)
    VALUES %s
    """

    # Обработка большими пачками по 2000 штук для максимальной загрузки GPU и быстрой вставки
    BATCH_SIZE = 2000
    start_time = time.time()

    with tqdm(total=total_chunks, unit="chunk", desc="GPU Векторизация") as pbar:
        for i in range(0, total_chunks, BATCH_SIZE):
            batch_texts = texts_to_embed[i:i + BATCH_SIZE]
            batch_meta = all_chunks_data[i:i + BATCH_SIZE]

            # 🚀 Считаем на CUDA ядрами видеокарты!
            embeddings = model.encode(
                batch_texts,
                batch_size=256,            # Размер пачки для GPU
                device=device,
                show_progress_bar=False,
                normalize_embeddings=True
            )

            # Формируем и сбрасываем в Postgres
            insert_data = []
            for (art_id, chunk_idx, chunk_txt), emb in zip(batch_meta, embeddings):
                insert_data.append((art_id, chunk_idx, chunk_txt, emb.tolist()))

            execute_values(pg_cur, insert_query, insert_data, template="(%s, %s, %s, %s::vector)")
            pg_conn.commit()

            pbar.update(len(batch_texts))

    elapsed = time.time() - start_time
    print(f"\n🎉 ВСЕ {total_chunks} ЧАНКОВ ЗАПИСАНЫ В POSTGRESQL!")
    print(f"Общее время: {elapsed:.1f} сек. Скорость: {total_chunks/elapsed:.1f} чанков/сек! 🔥")

    pg_cur.close()
    pg_conn.close()

if __name__ == "__main__":
    main()