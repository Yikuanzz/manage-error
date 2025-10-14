pipeline {
    agent none
    stages {
        stage('Build & Test') {
            agent {
                label 'build'
            }
            steps {
                script {
                    // 设置 Go 环境变量
                    sh '''
                        export GOROOT=/usr/local/go
                        export PATH=/usr/local/go/bin:$PATH
                        echo "Go 版本信息："
                        go version
                        echo "开始下载依赖..."
                        go mod download
                        echo "开始运行测试..."
                        go test -v ./...
                        echo "开始编译程序..."
                        go build -o error-app .
                        echo "构建成功！二进制文件已生成"
                        ls -lh error-app
                        
                        echo "检查静态资源文件..."
                        ls -lh *.tmpl || echo "⚠️ 未找到 .tmpl 模板文件"
                        
                        echo "准备打包部署制品..."
                        mkdir -p deploy
                        cp error-app deploy/
                        cp *.tmpl deploy/ 2>/dev/null || echo "⚠️ 没有模板文件需要复制"
                        cp .env deploy/ 2>/dev/null || echo "⚠️ 没有 .env 文件需要复制"
                        ls -la deploy/
                    '''
                }
                // 保存编译后的二进制文件、模板文件和配置文件
                archiveArtifacts artifacts: 'deploy/**', fingerprint: true
                // 暂存制品供后续阶段使用（包含二进制、.tmpl模板、.env配置）
                stash includes: 'deploy/**', name: 'app-artifacts'
            }
        }
        stage('Deploy to Production') {
            agent {
                label 'production'
            }
            steps {
                script {
                    // 恢复之前暂存的制品（包含二进制、模板文件和配置文件）
                    unstash 'app-artifacts'

                    // 定义变量
                    def appName = 'error-app'
                    def pidFile = "${appName}.pid"
                    def logFile = 'app.log'
                    def appPort = 6489
                    def healthCheckUrl = "http://localhost:${appPort}/"
                    def maxRetries = 15  // 最多重试15次
                    def retryInterval = 2  // 每次间隔2秒

                    sh """
                        set -e  # 遇错立即退出

                        echo '🧹 准备部署环境...'
                        
                        # 定义应用部署目录（工作空间之外）
                        DEPLOY_DIR="/home/online/apps/error-app"
                        mkdir -p \${DEPLOY_DIR}
                        cd \${DEPLOY_DIR}
                        
                        # 从 Jenkins 工作空间复制部署制品
                        echo '📦 解压部署制品...'
                        if [ -d "${WORKSPACE}/deploy" ]; then
                            # 复制所有文件（包括隐藏文件）
                            cp -rf ${WORKSPACE}/deploy/. \${DEPLOY_DIR}/
                            ls -lh ${appName} *.tmpl .env 2>/dev/null || echo "⚠️ 某些文件可能缺失"
                        else
                            echo "❌ deploy 目录不存在！"
                            exit 1
                        fi

                        # 验证必要文件存在
                        echo '🔍 验证部署文件...'
                        if [ ! -f "${appName}" ]; then
                            echo "❌ 缺少二进制文件: ${appName}"
                            exit 1
                        fi
                        if [ ! -f "index.tmpl" ]; then
                            echo "❌ 缺少模板文件: index.tmpl"
                            exit 1
                        fi
                        if [ ! -f ".env" ]; then
                            echo "❌ 缺少配置文件: .env"
                            exit 1
                        fi
                        echo "✅ 所有必要文件已就绪"

                        # 停止旧进程（通过 PID 文件）
                        if [ -f "${pidFile}" ]; then
                            OLD_PID=\$(cat ${pidFile})
                            if kill -0 \${OLD_PID} > /dev/null 2>&1; then
                                echo "🛑 发现旧进程 PID=\${OLD_PID}，正在优雅停止..."
                                kill \${OLD_PID} || true
                                
                                # 等待进程退出（最多5秒）
                                for i in {1..5}; do
                                    if ! kill -0 \${OLD_PID} > /dev/null 2>&1; then
                                        echo "✅ 旧进程已停止"
                                        break
                                    fi
                                    sleep 1
                                done
                                
                                # 强制终止仍未退出的进程
                                if kill -0 \${OLD_PID} > /dev/null 2>&1; then
                                    echo "⚠️ 强制终止进程..."
                                    kill -9 \${OLD_PID} > /dev/null 2>&1 || true
                                fi
                            fi
                            rm -f ${pidFile}
                        fi

                        # 通过端口清理残留进程（更彻底）
                        echo "🔍 检查端口 ${appPort} 是否被占用..."
                        if lsof -i:${appPort} -t > /dev/null 2>&1; then
                            echo "⚠️ 端口 ${appPort} 仍被占用，强制清理..."
                            lsof -i:${appPort} -t | xargs kill -9 > /dev/null 2>&1 || true
                            sleep 1
                        fi
                        echo "✅ 端口 ${appPort} 已空闲"

                        # 赋予执行权限
                        chmod +x ${appName}

                        # 设置生产环境变量
                        export GIN_MODE=release
                        export GODEBUG=netdns=go

                        # 确认当前工作目录
                        pwd
                        ls -la ${appName} *.tmpl .env
                        
                        # 启动新进程（确保在正确的目录）
                        echo "🚀 启动应用程序 ${appName}..."
                        cd \${DEPLOY_DIR}
                        
                        # 使用 setsid 和 JENKINS_NODE_COOKIE 双重保护防止 Jenkins 杀死进程
                        # setsid 会创建新的会话，使进程完全脱离当前终端
                        export JENKINS_NODE_COOKIE=dontKillMe
                        setsid nohup ./${appName} > ${logFile} 2>&1 < /dev/null &
                        NEW_PID=\$!
                        
                        echo \${NEW_PID} > ${pidFile}
                        echo "📝 新进程已启动，PID: \${NEW_PID}，日志: ${logFile}"

                        # 等待应用初始化
                        echo "⏳ 等待应用初始化..."
                        sleep 3

                        # 验证进程是否存活
                        if ! ps -p \${NEW_PID} > /dev/null; then
                            echo "❌ 进程 \${NEW_PID} 启动后立即退出，请检查日志："
                            tail -n 50 ${logFile} || echo "无日志输出"
                            exit 1
                        fi
                        echo "✅ 进程存活检查通过"
                        
                        # 输出启动日志（用于调试）
                        echo "📋 启动日志："
                        tail -n 10 ${logFile} || echo "暂无日志"

                        # HTTP 健康检查（防止假启动）
                        echo "🏥 开始 HTTP 健康检查 (${healthCheckUrl})..."
                        RETRY_COUNT=0
                        SUCCESS=false
                        
                        while [ \${RETRY_COUNT} -lt ${maxRetries} ]; do
                            RETRY_COUNT=\$((RETRY_COUNT + 1))
                            echo "尝试 \${RETRY_COUNT}/${maxRetries}..."
                            
                            # 检查进程是否还活着
                            if ! ps -p \${NEW_PID} > /dev/null; then
                                echo "❌ 进程 \${NEW_PID} 已退出！"
                                tail -n 30 ${logFile}
                                exit 1
                            fi
                            
                            # 尝试 HTTP 请求
                            if curl -f -s -o /dev/null -w "%{http_code}" ${healthCheckUrl} | grep -q "200"; then
                                echo "✅ HTTP 健康检查成功！服务已就绪"
                                SUCCESS=true
                                break
                            fi
                            
                            if [ \${RETRY_COUNT} -lt ${maxRetries} ]; then
                                echo "⏳ 服务未就绪，${retryInterval}秒后重试..."
                                sleep ${retryInterval}
                            fi
                        done
                        
                        if [ "\${SUCCESS}" != "true" ]; then
                            echo "❌ HTTP 健康检查失败！服务在 \$((${maxRetries} * ${retryInterval})) 秒内未响应"
                            echo "📄 应用日志："
                            tail -n 30 ${logFile}
                            echo ""
                            echo "🔍 端口监听状态："
                            netstat -tlnp | grep ${appPort} || echo "端口未监听"
                            echo ""
                            echo "📊 进程状态："
                            ps -fp \${NEW_PID} || echo "进程已退出"
                            
                            # 清理失败的进程
                            kill -9 \${NEW_PID} > /dev/null 2>&1 || true
                            rm -f ${pidFile}
                            exit 1
                        fi

                        echo ""
                        echo "🎉 应用部署成功！"
                        echo "📊 进程信息："
                        ps -fp \${NEW_PID}
                        echo ""
                        echo "🌐 服务地址: http://localhost:${appPort}"
                        echo "📄 应用日志 (最新15行):"
                        tail -n 15 ${logFile} || echo "暂无日志输出"
                        echo ""
                        
                        # 最终确认：再次验证进程存活（防止假象）
                        echo "🔒 最终确认进程状态..."
                        sleep 1
                        if ps -p \${NEW_PID} > /dev/null 2>&1; then
                            echo "✅ 进程 \${NEW_PID} 确认存活！"
                        else
                            echo "❌ 警告：进程 \${NEW_PID} 已退出！"
                            exit 1
                        fi
                        
                        echo "✅ 部署验证完成，服务运行正常！"
                    """
                }
            }
        }
    }
    post {
        success {
            node('master') {
                echo '🎉 Pipeline 执行成功！应用已部署到生产环境'
                // 邮件通知已暂时禁用，如需启用请配置 Jenkins 邮件服务器后取消注释
                /*
                script {
                    try {
                        emailext (
                            subject: "✅ Jenkins 构建成功 - ${env.JOB_NAME} #${env.BUILD_NUMBER}",
                            body: """
                                <h2 style="color: green;">🎉 构建与部署成功！</h2>
                                <p><strong>项目名称：</strong>${env.JOB_NAME}</p>
                                <p><strong>构建编号：</strong>#${env.BUILD_NUMBER}</p>
                                <p><strong>构建状态：</strong><span style="color: green; font-weight: bold;">SUCCESS</span></p>
                                <p><strong>构建时间：</strong>${new Date()}</p>
                                <p><strong>Git 分支：</strong>${env.GIT_BRANCH ?: 'main'}</p>
                                <hr>
                                <h3>✅ 部署详情</h3>
                                <ul>
                                    <li>✅ 应用程序已成功编译</li>
                                    <li>✅ 静态资源（模板文件、配置文件）已打包</li>
                                    <li>✅ 已通过 HTTP 健康检查</li>
                                    <li>✅ 服务运行正常</li>
                                </ul>
                                <p><strong>应用监听端口：</strong>8283</p>
                                <p><strong>访问地址：</strong><code>http://服务器IP:8283</code></p>
                                <hr>
                                <p><a href="${env.BUILD_URL}">点击查看详细构建日志</a></p>
                            """,
                            to: '13249113091@163.com',
                            mimeType: 'text/html'
                        )
                    } catch (Exception e) {
                        echo "📧 发送成功邮件失败: ${e.getMessage()}"
                    }
                }
                */
            }
        }
        failure {
            node('master') {
                echo '❌ Pipeline 执行失败，请检查日志'
                // 邮件通知已暂时禁用，如需启用请配置 Jenkins 邮件服务器后取消注释
                /*
                script {
                    try {
                        emailext (
                            subject: "❌ Jenkins 构建失败 - ${env.JOB_NAME} #${env.BUILD_NUMBER}",
                            body: """
                                <h2 style="color: red;">❌ 构建或部署失败！</h2>
                                <p><strong>项目名称：</strong>${env.JOB_NAME}</p>
                                <p><strong>构建编号：</strong>#${env.BUILD_NUMBER}</p>
                                <p><strong>构建状态：</strong><span style="color: red; font-weight: bold;">FAILURE</span></p>
                                <p><strong>构建时间：</strong>${new Date()}</p>
                                <p><strong>Git 分支：</strong>${env.GIT_BRANCH ?: 'main'}</p>
                                <hr>
                                <h3 style="color: red;">⚠️ 可能的失败原因</h3>
                                <ul>
                                    <li>编译错误或测试失败</li>
                                    <li>静态资源文件缺失（模板文件、配置文件）</li>
                                    <li>进程启动失败</li>
                                    <li>HTTP 健康检查失败（假启动）</li>
                                    <li>端口被占用</li>
                                </ul>
                                <p style="color: red; font-weight: bold;">请立即检查控制台日志定位问题！</p>
                                <hr>
                                <p><a href="${env.BUILD_URL}console" style="color: white; background-color: red; padding: 10px; text-decoration: none; border-radius: 5px;">点击查看控制台日志</a></p>
                            """,
                            to: '13249113091@163.com',
                            mimeType: 'text/html'
                        )
                    } catch (Exception e) {
                        echo "📧 发送失败邮件失败: ${e.getMessage()}"
                    }
                }
                */
            }
        }
        always {
            node('master') {
                echo '✅ Pipeline 执行完成'
                // 注意：由于 agent none，这里无法执行 cleanWs()
                // Jenkins 会自动管理工作空间，或者在 Job 配置中启用 "Discard Old Builds"
            }
        }
    }
}