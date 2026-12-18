cd /opt/course/lesson-users
openssl genrsa -out sam.key 2048
openssl req -new -key sam.key -subj "/CN=sam" -out sam.csr
