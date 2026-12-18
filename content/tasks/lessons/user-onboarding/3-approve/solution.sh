k certificate approve sam
until k get csr sam -o jsonpath='{.status.certificate}' | grep -q .; do sleep 1; done
k get csr sam -o jsonpath='{.status.certificate}' | base64 -d > /opt/course/lesson-users/sam.crt
