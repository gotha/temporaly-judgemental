import boto3
import json
import random
from botocore.exceptions import ClientError

download_bucket_name = "mybucket1"
upload_bucket_name = "mybucket2"

"""Read all files in S3 bucket one by one and print their content"""
s3_client = boto3.client(
    's3',
    aws_access_key_id='admin123',
    aws_secret_access_key='admin123',
    endpoint_url='http://localhost:9000',
    region_name='us-east-1'
)

def read_all_files_in_bucket(cb):

    try:
        # List all objects in the bucket
        response = s3_client.list_objects_v2(Bucket=download_bucket_name)

        if 'Contents' not in response:
            print(f"No objects found in bucket {download_bucket_name}")
            return

        # Iterate through each object
        for obj in response['Contents']:
            key = obj['Key']
            print(f"\n--- Reading file: {key} ---")

            try:
                # Get the object content
                obj_response = s3_client.get_object(Bucket=download_bucket_name, Key=key)
                content = obj_response['Body'].read()

                # Try to decode as text, fallback to binary representation
                try:
                    text_content = content.decode('utf-8')
                    cb(key, text_content)
                except UnicodeDecodeError:
                    print(f"Binary file - size: {len(content)} bytes")
                    print(f"First 100 bytes: {content[:100]}")

            except ClientError as e:
                print(f"Error reading {key}: {e}")

    except ClientError as e:
        print(f"Error listing objects in bucket {download_bucket_name}: {e}")

def upload_processed_file(key, content):
    s3_client.put_object(Bucket=upload_bucket_name, Key=key, Body=content)

def process(file_name, content):
    data = json.loads(content)
    value = json.loads(data['value'])
    value["verdict"] = evaluate(value["sentence1"], value["sentence2"])
    data['value'] = json.dumps(value)

    upload_processed_file(file_name, json.dumps(data))
    return

def evaluate(str1, str2) -> bool:
    return random.choice([True, False])

# Usage
if __name__ == "__main__":
    read_all_files_in_bucket(process)
