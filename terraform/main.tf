provider "aws" {
  region = var.aws_region
}

data "aws_vpc" "default" {
  default = true
}

resource "aws_security_group" "app_sg" {
  name        = "microservices_sg"
  description = "Allow inbound traffic for web, monitoring, and intra-cluster communication"
  vpc_id      = data.aws_vpc.default.id 

  # Allow all internal communication between nodes in this security group (Needed for Swarm/K8s)
  ingress {
    from_port = 0
    to_port   = 0
    protocol  = "-1"
    self      = true
  }

  # Web Traffic
  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  
  # App / NodePort Traffic
  ingress {
    from_port   = 3000
    to_port     = 3000
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  
  # Prometheus
  ingress {
    from_port   = 9090
    to_port     = 9090
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  
  # SSH
  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# Provision Docker Swarm Nodes (1 Manager, 1 Worker)
resource "aws_instance" "swarm_nodes" {
  count                  = 2
  ami                    = var.ami_id
  instance_type          = var.instance_type
  key_name               = var.key_name
  vpc_security_group_ids = [aws_security_group.app_sg.id]

  tags = {
    Name = count.index == 0 ? "swarm-manager" : "swarm-worker-${count.index}"
    Role = "docker-swarm"
  }
}

# Provision Kubernetes Nodes (1 Master, 1 Worker)
resource "aws_instance" "k8s_nodes" {
  count                  = 2
  ami                    = var.ami_id
  instance_type          = var.instance_type
  key_name               = var.key_name
  vpc_security_group_ids = [aws_security_group.app_sg.id]

  tags = {
    Name = count.index == 0 ? "k8s-master" : "k8s-worker-${count.index}"
    Role = "kubernetes"
  }
}