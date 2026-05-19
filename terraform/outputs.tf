output "swarm_manager_public_ip" {
  description = "Public IP address of the Docker Swarm Manager node"
  value       = aws_instance.swarm_nodes[0].public_ip
}

output "swarm_worker_public_ips" {
  description = "Public IP addresses of the Docker Swarm Worker nodes"
  value       = slice(aws_instance.swarm_nodes[*].public_ip, 1, length(aws_instance.swarm_nodes))
}

output "k8s_master_public_ip" {
  description = "Public IP address of the Kubernetes Master node"
  value       = aws_instance.k8s_nodes[0].public_ip
}

output "k8s_worker_public_ips" {
  description = "Public IP addresses of the Kubernetes Worker nodes"
  value       = slice(aws_instance.k8s_nodes[*].public_ip, 1, length(aws_instance.k8s_nodes))
}

# --- Private IPs (Useful for intra-cluster communication configurations) ---

output "swarm_manager_private_ip" {
  description = "Private IP address of the Docker Swarm Manager node"
  value       = aws_instance.swarm_nodes[0].private_ip
}

output "k8s_master_private_ip" {
  description = "Private IP address of the Kubernetes Master node"
  value       = aws_instance.k8s_nodes[0].private_ip
}